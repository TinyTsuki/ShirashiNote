// Package main 是桌面程序入口：初始化日志后启动 Wails 应用（见 internal/wailsapp）。
package main

import (
	"log"
	"runtime/debug"

	"vanilla.xin/shirashi/internal/logx"
	"vanilla.xin/shirashi/internal/wailsapp"
)

// main 启动应用；若发生未捕获 panic，会同时写入标准错误与 logx，避免进程静默崩溃。
func main() {
	defer func() {
		if r := recover(); r != nil {
			st := string(debug.Stack())
			log.Printf("panic: %v\n%s", r, st)
			logx.L.Error("uncaught panic in main", "recover", r, "stack", st)
		}
	}()
	if err := wailsapp.Run(); err != nil {
		log.Fatal(err)
	}
}
