// Package logx 基于标准库 slog 提供全局日志器 L 与级别/来源行配置。
// region 日志（log/slog，类似 slf4j 级别）
package logx

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"vanilla.xin/shirashi/internal/model"
)

var (
	mu         sync.RWMutex
	L          = slog.New(slog.DiscardHandler)
	activeFile *dailyFileWriter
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
	apply(level, "", model.DefaultSettings().LogRetentionDays)
}

func ApplyWithDir(level model.LogLevel, dataDir string, retentionDays int) {
	apply(level, dataDir, retentionDays)
}

func ApplyWithLogDir(level model.LogLevel, logDir string, retentionDays int) {
	applyToLogDir(level, logDir, retentionDays)
}

func apply(level model.LogLevel, dataDir string, retentionDays int) {
	logDir := ""
	if dataDir != "" {
		logDir = filepath.Join(dataDir, "logs")
	}
	applyToLogDir(level, logDir, retentionDays)
}

func applyToLogDir(level model.LogLevel, logDir string, retentionDays int) {
	mu.Lock()
	defer mu.Unlock()
	if activeFile != nil {
		_ = activeFile.Close()
		activeFile = nil
	}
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

	var w io.Writer = os.Stderr
	if logDir != "" {
		fw := newDailyFileWriter(logDir, "shirashi", model.NormalizeLogRetentionDays(retentionDays))
		activeFile = fw
		w = io.MultiWriter(os.Stderr, fw)
	}
	L = slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{
		Level:     min,
		AddSource: addSource,
	}))
}

type dailyFileWriter struct {
	mu            sync.Mutex
	dir           string
	prefix        string
	retentionDays int
	date          string
	file          *os.File
	cleanupDate   string
}

func newDailyFileWriter(dir, prefix string, retentionDays int) *dailyFileWriter {
	return &dailyFileWriter{
		dir:           dir,
		prefix:        prefix,
		retentionDays: model.NormalizeLogRetentionDays(retentionDays),
	}
}

func (w *dailyFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now()
	date := now.Format("2006-01-02")
	if err := w.rotateLocked(date); err != nil {
		return 0, err
	}
	if w.cleanupDate != date {
		w.cleanupDate = date
		w.cleanupLocked(now)
	}
	return w.file.Write(p)
}

func (w *dailyFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

func (w *dailyFileWriter) rotateLocked(date string) error {
	if w.file != nil && w.date == date {
		return nil
	}
	if err := os.MkdirAll(w.dir, 0o755); err != nil {
		return err
	}
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	path := filepath.Join(w.dir, w.prefix+"-"+date+".log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	w.file = f
	w.date = date
	return nil
}

func (w *dailyFileWriter) cleanupLocked(now time.Time) {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}
	cutoff := now.AddDate(0, 0, -w.retentionDays)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, w.prefix+"-") || !strings.HasSuffix(name, ".log") {
			continue
		}
		dateText := strings.TrimSuffix(strings.TrimPrefix(name, w.prefix+"-"), ".log")
		t, err := time.ParseInLocation("2006-01-02", dateText, time.Local)
		if err != nil || !t.Before(cutoff) {
			continue
		}
		_ = os.Remove(filepath.Join(w.dir, name))
	}
}

// RecoverPanic 供 defer 使用，将 panic 记入当前 logx 配置（通常为 stderr）。
func RecoverPanic(label string) {
	if r := recover(); r != nil {
		L.Error("panic recovered", "label", label, "recover", r, "stack", string(debug.Stack()))
	}
}

// endregion 日志（log/slog，类似 slf4j 级别）
