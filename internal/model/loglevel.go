package model

import "strings"

type LogLevel string

const (
	LogLevelOff   LogLevel = "off"
	LogLevelAuto  LogLevel = "auto"
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// NormalizeLogLevel 映射用户配置串到 LogLevel；未知值回退 auto。
func NormalizeLogLevel(s string) LogLevel {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return LogLevelAuto
	}
	switch LogLevel(s) {
	case LogLevelOff, LogLevelAuto, LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError:
		return LogLevel(s)
	default:
		return LogLevelAuto
	}
}
