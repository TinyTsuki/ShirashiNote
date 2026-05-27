// Package reminder 提供后台 ticker：周期性查询到期未提醒待办，在静音时段外发送通知并推进下一次提醒。
package reminder

import (
	"context"
	"sync"
	"time"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/storage"
)

// Notifier 抽象系统通知发送，便于单元测试或在非 Wails 环境替换实现。
type Notifier interface {
	Notify(title, body string, todoID int64, desktop, dialog bool) bool
}

// Policy 从设置派生的通知偏好：静音窗口与全局默认桌面/对话框。
type Policy struct {
	QuietStart, QuietEnd        string
	NotifyDesktop, NotifyDialog bool
}

// PolicyFromSettings 将 Settings 转成循环使用的快照；静音关闭时用空串表示不参与判断。
func PolicyFromSettings(s model.Settings) Policy {
	qs, qe := s.QuietStart, s.QuietEnd
	if !s.QuietHoursEnabled {
		qs, qe = "", ""
	}
	return Policy{
		QuietStart:    qs,
		QuietEnd:      qe,
		NotifyDesktop: s.NotifyDesktop,
		NotifyDialog:  s.NotifyDialog,
	}
}

// Loop 在独立 goroutine 中运行 store 查询并在内存去重同一待办的重复轰炸。
type Loop struct {
	mu     sync.Mutex
	seen   map[int64]struct{}
	pol    Policy
	store  *storage.Store
	notify Notifier
}

// NewLoop 初始化空 seen 映射与初始策略快照。
func NewLoop(n Notifier, s *storage.Store, p Policy) *Loop {
	return &Loop{
		seen:   map[int64]struct{}{},
		notify: n,
		store:  s,
		pol:    p,
	}
}

// SetPolicy 在设置保存后替换策略（如全局通知开关）。
func (l *Loop) SetPolicy(p Policy) {
	l.mu.Lock()
	l.pol = p
	l.mu.Unlock()
}

// Forget 从去重表中移除某个待办 ID（成功写库更新下一提醒时刻后调用，允许再次触发）。
func (l *Loop) Forget(id int64) {
	l.mu.Lock()
	delete(l.seen, id)
	l.mu.Unlock()
}

// ResetSeen 清空去重映射（多用于导入备份或大批量设置变更）。
func (l *Loop) ResetSeen() {
	l.mu.Lock()
	l.seen = map[int64]struct{}{}
	l.mu.Unlock()
}

// Run 阻塞直至 ctx 取消：启动时先扫一次，之后短间隔唤醒检查到期提醒。
func (l *Loop) Run(ctx context.Context) {
	l.TickNow(ctx)
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			l.tick(ctx, now)
		}
	}
}

// TickNow 立即检查一次到期提醒，用于保存任务后尽快触发已到点的提醒。
func (l *Loop) TickNow(ctx context.Context) {
	l.tick(ctx, time.Now())
}

// tick 拉取已到期的未完成待办列表；静音则跳过；逐条仅在首次出现时发通知并重算 next_reminder_at。
func (l *Loop) tick(ctx context.Context, now time.Time) {
	list, err := l.store.DueReminderRules(ctx, now)
	if err != nil || len(list) == 0 {
		return
	}
	l.mu.Lock()
	pol := l.pol
	l.mu.Unlock()
	if model.InQuietHours(now, pol.QuietStart, pol.QuietEnd) {
		return
	}
	for _, item := range list {
		td := item.Todo
		rule := item.Rule
		l.mu.Lock()
		_, dup := l.seen[rule.ID]
		if !dup {
			l.seen[rule.ID] = struct{}{}
		}
		l.mu.Unlock()
		if dup {
			continue
		}
		desktop := rule.Desktop
		dialogOn := rule.Dialog
		if !desktop && !dialogOn {
			desktop = pol.NotifyDesktop
			dialogOn = pol.NotifyDialog
		}
		if !desktop && !dialogOn {
			desktop = true
		}
		delivered := false
		if (desktop || dialogOn) && l.notify != nil {
			delivered = l.notify.Notify("白芷笺 · 提醒", td.Title, td.ID, desktop, dialogOn)
		}
		if !delivered {
			l.mu.Lock()
			delete(l.seen, rule.ID)
			l.mu.Unlock()
			continue
		}
		if err := l.store.AdvanceReminderRule(ctx, td, rule, now); err == nil {
			l.Forget(rule.ID)
		}
	}
}
