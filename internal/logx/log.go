// Package logx 基于标准库 slog 提供全局日志器 L 与级别/来源行配置。
// region 日志（log/slog，类似 slf4j 级别）
package logx

import (
	"log/slog"
	"os"
	"runtime/debug"
	"strings"
	"sync"

	"vanilla.xin/shirashi/internal/model"
)

var (
	mu sync.RWMutex
	L  = slog.New(slog.DiscardHandler)
)

// IsProd 通过环境变量判断是否为生产行为（日志 auto 级别与是否附加源码路径会用到）。
func IsProd() bool {
	e := strings.ToLower(strings.TrimSpace(os.Getenv("SHIRASHI_ENV")))
	switch e {
	case "prod", "production", "release":
		return true
	}
	if strings.TrimSpace(os.Getenv("SHIRASHI_PRODUCTION")) == "1" {
		return true
	}
	return false
}

// Apply 根据用户设置的 LogLevel 重新构建 TextHandler；off 使用 DiscardHandler 完全静默。
func Apply(level model.LogLevel) {
	mu.Lock()
	defer mu.Unlock()
	lv := model.NormalizeLogLevel(string(level))

	if lv == model.LogLevelOff {
		L = slog.New(slog.DiscardHandler)
		return
	}

	min := slog.LevelInfo
	addSource := false
	switch lv {
	case model.LogLevelAuto:
		if IsProd() {
			min = slog.LevelInfo
		} else {
			min = slog.LevelDebug
		}
		addSource = !IsProd()
	case model.LogLevelDebug:
		min = slog.LevelDebug
		addSource = true
	case model.LogLevelInfo:
		min = slog.LevelInfo
	case model.LogLevelWarn:
		min = slog.LevelWarn
	case model.LogLevelError:
		min = slog.LevelError
	default:
		if IsProd() {
			min = slog.LevelInfo
		} else {
			min = slog.LevelDebug
		}
		addSource = !IsProd()
	}

	L = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level:     min,
		AddSource: addSource,
	}))
}

// RecoverPanic 供 defer 使用，将 panic 记入当前 logx 配置（通常为 stderr）。
func RecoverPanic(label string) {
	if r := recover(); r != nil {
		L.Error("panic recovered", "label", label, "recover", r, "stack", string(debug.Stack()))
	}
}

// endregion 日志（log/slog，类似 slf4j 级别）
