package calendarx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const DefaultAilccBaseURL = "https://holiday.ailcc.com"

// AilccProvider 获取中国法定节假日及调休工作日。
type AilccProvider struct {
	client  *http.Client
	baseURL string
}

func NewAilccProvider(client *http.Client, baseURL string) *AilccProvider {
	if client == nil {
		client = &http.Client{Timeout: 6 * time.Second}
	}
	return &AilccProvider{client: client, baseURL: strings.TrimRight(baseURL, "/")}
}

type ailccResponse struct {
	Code    int                    `json:"code"`
	Holiday map[string]ailccRecord `json:"holiday"`
}

type ailccRecord struct {
	Holiday   bool   `json:"holiday"`
	Name      string `json:"name"`
	Date      string `json:"date"`
	Lunar     string `json:"cnLunar"`
	ExtraInfo string `json:"extra_info"`
}

// Year 返回指定年份的远端事件及可原样持久化的响应 JSON。
func (p *AilccProvider) Year(ctx context.Context, year int) ([]Event, []byte, error) {
	if year < 2000 || year > 2100 {
		return nil, nil, errors.New("holiday year out of range")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/api/holiday/year/%d", p.baseURL, year), nil)
	if err != nil {
		return nil, nil, err
	}
	request.Header.Set("Accept", "application/json")
	response, err := p.client.Do(request)
	if err != nil {
		return nil, nil, fmt.Errorf("fetch public holidays: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4<<10))
		return nil, nil, fmt.Errorf("fetch public holidays: status %d", response.StatusCode)
	}
	payload, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return nil, nil, err
	}
	events, err := ParseAilccYear(payload)
	if err != nil {
		return nil, nil, err
	}
	return events, payload, nil
}

// ParseAilccYear 解析缓存或网络返回的按年法定节假日数据。
func ParseAilccYear(payload []byte) ([]Event, error) {
	var decoded ailccResponse
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return nil, fmt.Errorf("decode public holidays: %w", err)
	}
	if decoded.Code != 0 || decoded.Holiday == nil {
		return nil, errors.New("invalid public holiday response")
	}
	events := make([]Event, 0, len(decoded.Holiday))
	for _, record := range decoded.Holiday {
		name := strings.TrimSpace(record.ExtraInfo)
		if name == "" {
			name = strings.TrimSpace(record.Name)
			name = strings.TrimSuffix(strings.TrimSuffix(name, "（休）"), "（班）")
		}
		date, dateErr := time.Parse("2006-01-02", record.Date)
		if dateErr != nil || strings.TrimSpace(name) == "" || date.Year() < 2000 || date.Year() > 2100 {
			return nil, errors.New("invalid public holiday record")
		}
		kind := KindPublicHoliday
		if !record.Holiday {
			kind = KindAdjustedWorkday
		}
		events = append(events, Event{
			Date: record.Date, Name: name, Kind: kind, Holiday: record.Holiday,
			Workday: !record.Holiday, Lunar: strings.TrimSpace(record.Lunar),
		})
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].Date < events[j].Date })
	return events, nil
}
