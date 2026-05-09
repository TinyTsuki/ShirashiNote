// region 截止日期轮询提醒
package reminder

import (
	"context"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"xin.vanilla/shirashi/internal/storage"
)

type Loop struct {
	mu    sync.Mutex
	seen  map[int64]struct{}
	store *storage.Store
	win   fyne.Window
}

func NewLoop(s *storage.Store, w fyne.Window) *Loop {
	return &Loop{seen: map[int64]struct{}{}, store: s, win: w}
}

func (l *Loop) Forget(id int64) {
	l.mu.Lock()
	delete(l.seen, id)
	l.mu.Unlock()
}

func (l *Loop) Run(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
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

func (l *Loop) tick(ctx context.Context, now time.Time) {
	list, err := l.store.DueNotDone(ctx, now)
	if err != nil || len(list) == 0 {
		return
	}
	for _, td := range list {
		l.mu.Lock()
		_, dup := l.seen[td.ID]
		if !dup {
			l.seen[td.ID] = struct{}{}
		}
		l.mu.Unlock()
		if dup {
			continue
		}
		title := td.Title
		fyne.Do(func() {
			dialog.ShowInformation("白芷笺 · 提醒", title, l.win)
		})
	}
}

// endregion 截止日期轮询提醒
