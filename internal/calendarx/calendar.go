// Package calendarx 提供公历、农历、传统节日与节气之间的稳定转换。
package calendarx

import (
	"container/list"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/6tail/lunar-go/calendar"
)

const (
	KindPublicHoliday       = "public_holiday"
	KindAdjustedWorkday     = "adjusted_workday"
	KindTraditionalFestival = "traditional_festival"
	KindSolarFestival       = "solar_festival"
	KindSolarTerm           = "solar_term"
)

// Event 是节日订阅界面的统一日历事件。
type Event struct {
	Date    string `json:"date"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Holiday bool   `json:"holiday"`
	Workday bool   `json:"workday"`
	Lunar   string `json:"lunar"`
}

// DateInfo 同时表达一个公历日期及其农历表示。
type DateInfo struct {
	SolarDate  string `json:"solar_date"`
	LunarYear  int    `json:"lunar_year"`
	LunarMonth int    `json:"lunar_month"`
	LunarDay   int    `json:"lunar_day"`
	LeapMonth  bool   `json:"leap_month"`
	LunarText  string `json:"lunar_text"`
}

// SolarToLunar 将 YYYY-MM-DD 公历日期转换为农历。
func SolarToLunar(date string) (DateInfo, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(date))
	if err != nil {
		return DateInfo{}, fmt.Errorf("invalid solar date: %w", err)
	}
	if parsed.Year() < 1900 || parsed.Year() > 2100 {
		return DateInfo{}, errors.New("calendar year out of range")
	}
	solar := calendar.NewSolarFromYmd(parsed.Year(), int(parsed.Month()), parsed.Day())
	lunar := solar.GetLunar()
	month := lunar.GetMonth()
	return DateInfo{
		SolarDate:  date,
		LunarYear:  lunar.GetYear(),
		LunarMonth: abs(month),
		LunarDay:   lunar.GetDay(),
		LeapMonth:  month < 0,
		LunarText:  leapPrefix(month) + lunar.GetMonthInChinese() + "月" + lunar.GetDayInChinese(),
	}, nil
}

// LunarToSolar 将农历年月日转换为公历；闰月由 leap 指定。
func LunarToSolar(year, month, day int, leap bool) (out DateInfo, err error) {
	if year < 1900 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 30 {
		return DateInfo{}, errors.New("invalid lunar date")
	}
	requestedMonth := month
	if leap {
		requestedMonth = -month
	}
	defer func() {
		if recover() != nil {
			out = DateInfo{}
			err = errors.New("invalid lunar date")
		}
	}()
	lunar := calendar.NewLunarFromYmd(year, requestedMonth, day)
	// 该库会把超出月份天数的日期顺延；必须回读校验，避免静默接受无效输入。
	if lunar.GetYear() != year || lunar.GetMonth() != requestedMonth || lunar.GetDay() != day {
		return DateInfo{}, errors.New("invalid lunar date")
	}
	solar := lunar.GetSolar()
	return DateInfo{
		SolarDate:  fmt.Sprintf("%04d-%02d-%02d", solar.GetYear(), solar.GetMonth(), solar.GetDay()),
		LunarYear:  year,
		LunarMonth: month,
		LunarDay:   day,
		LeapMonth:  leap,
		LunarText:  leapPrefix(requestedMonth) + lunar.GetMonthInChinese() + "月" + lunar.GetDayInChinese(),
	}, nil
}

// LocalEvents 离线计算指定公历年的传统节日、公历节日与二十四节气。
func LocalEvents(year int) ([]Event, error) {
	if year < 1900 || year > 2100 {
		return nil, errors.New("calendar year out of range")
	}
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(1, 0, 0)
	var events []Event
	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		date := day.Format("2006-01-02")
		solar := calendar.NewSolarFromYmd(day.Year(), int(day.Month()), day.Day())
		lunar := solar.GetLunar()
		lunarText := leapPrefix(lunar.GetMonth()) + lunar.GetMonthInChinese() + "月" + lunar.GetDayInChinese()
		for _, name := range listStrings(lunar.GetFestivals()) {
			events = append(events, Event{Date: date, Name: name, Kind: KindTraditionalFestival, Lunar: lunarText})
		}
		for _, name := range listStrings(solar.GetFestivals()) {
			events = append(events, Event{Date: date, Name: name, Kind: KindSolarFestival, Lunar: lunarText})
		}
		if name := strings.TrimSpace(lunar.GetJieQi()); name != "" {
			events = append(events, Event{Date: date, Name: name, Kind: KindSolarTerm, Lunar: lunarText})
		}
	}
	return MergeEvents(events), nil
}

// MergeEvents 合并、去重并按日期排序事件。
func MergeEvents(groups ...[]Event) []Event {
	seen := make(map[string]struct{})
	var out []Event
	for _, group := range groups {
		for _, event := range group {
			key := event.Date + "\x00" + event.Kind + "\x00" + event.Name
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, event)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}

func listStrings(items *list.List) []string {
	if items == nil {
		return nil
	}
	out := make([]string, 0, items.Len())
	for item := items.Front(); item != nil; item = item.Next() {
		if value, ok := item.Value.(string); ok && strings.TrimSpace(value) != "" {
			out = append(out, strings.TrimSpace(value))
		}
	}
	return out
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func leapPrefix(month int) string {
	if month < 0 {
		return "闰"
	}
	return ""
}
