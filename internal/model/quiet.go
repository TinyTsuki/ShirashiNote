package model

import (
	"strconv"
	"strings"
	"time"
)

// InQuietHours 判断 now 是否落在 [start,end) 半开区间；若 start>end 视为跨午夜（如 22:00–07:00）。
func InQuietHours(now time.Time, startHHMM, endHHMM string) bool {
	startHHMM = strings.TrimSpace(startHHMM)
	endHHMM = strings.TrimSpace(endHHMM)
	if startHHMM == "" || endHHMM == "" {
		return false
	}
	sm, ok1 := parseHM(startHHMM)
	em, ok2 := parseHM(endHHMM)
	if !ok1 || !ok2 {
		return false
	}
	min := now.Hour()*60 + now.Minute()
	if sm == em {
		return false
	}
	if sm < em {
		return min >= sm && min < em
	}
	return min >= sm || min < em
}

// parseHM 解析 "HH:MM" 为自 00:00 起的分钟偏移。
func parseHM(s string) (minutes int, ok bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, false
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, false
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}
