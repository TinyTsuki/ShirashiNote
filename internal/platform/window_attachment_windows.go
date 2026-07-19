//go:build windows

package platform

import (
	"sort"
	"sync"

	"vanilla.xin/shirashi/internal/windowplace"
)

// windowAttachmentRegistry 保存运行期的有向吸附关系：跟随窗口 -> 锚点窗口。
type windowAttachmentRegistry struct {
	mu     sync.RWMutex
	parent map[uintptr]uintptr
}

func newWindowAttachmentRegistry() *windowAttachmentRegistry {
	return &windowAttachmentRegistry{parent: make(map[uintptr]uintptr)}
}

func (r *windowAttachmentRegistry) attach(follower, anchor uintptr) bool {
	if follower == 0 || anchor == 0 || follower == anchor {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for current := anchor; current != 0; current = r.parent[current] {
		if current == follower {
			return false
		}
	}
	r.parent[follower] = anchor
	return true
}

func (r *windowAttachmentRegistry) detach(follower uintptr) {
	r.mu.Lock()
	delete(r.parent, follower)
	r.mu.Unlock()
}

func (r *windowAttachmentRegistry) remove(hwnd uintptr) {
	r.mu.Lock()
	delete(r.parent, hwnd)
	for follower, anchor := range r.parent {
		if anchor == hwnd {
			delete(r.parent, follower)
		}
	}
	r.mu.Unlock()
}

func (r *windowAttachmentRegistry) descendants(anchor uintptr) []uintptr {
	r.mu.RLock()
	defer r.mu.RUnlock()
	seen := map[uintptr]struct{}{anchor: {}}
	queue := []uintptr{anchor}
	result := make([]uintptr, 0, 4)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		children := make([]uintptr, 0, 2)
		for follower, parent := range r.parent {
			if parent != current {
				continue
			}
			if _, exists := seen[follower]; exists {
				continue
			}
			seen[follower] = struct{}{}
			children = append(children, follower)
		}
		sort.Slice(children, func(i, j int) bool { return children[i] < children[j] })
		result = append(result, children...)
		queue = append(queue, children...)
	}
	return result
}

func attachmentTargetForSnap(surface windowplace.Rect, result windowplace.SnapResult, targets []nativeSnapTarget) uintptr {
	indices := []int{result.TargetX, result.TargetY}
	bestOverlap := 0
	var best uintptr
	seen := make(map[int]struct{}, len(indices))
	for _, index := range indices {
		if index < 0 || index >= len(targets) {
			continue
		}
		if _, exists := seen[index]; exists {
			continue
		}
		seen[index] = struct{}{}
		target := targets[index]
		if !target.appWindow {
			continue
		}
		overlap := adjacentSurfaceOverlap(surface, target.rect)
		if overlap > bestOverlap {
			bestOverlap = overlap
			best = target.hwnd
		}
	}
	return best
}

func adjacentSurfaceOverlap(a, b windowplace.Rect) int {
	aRight, aBottom := a.X+a.Width, a.Y+a.Height
	bRight, bBottom := b.X+b.Width, b.Y+b.Height
	if aRight == b.X || a.X == bRight {
		return positiveRangeOverlap(a.Y, aBottom, b.Y, bBottom)
	}
	if aBottom == b.Y || a.Y == bBottom {
		return positiveRangeOverlap(a.X, aRight, b.X, bRight)
	}
	return 0
}

func positiveRangeOverlap(aStart, aEnd, bStart, bEnd int) int {
	start := max(aStart, bStart)
	end := min(aEnd, bEnd)
	return max(0, end-start)
}

var attachedWindows = newWindowAttachmentRegistry()

// AttachedWindowDescendants 返回随锚点窗口共同移动的应用窗口句柄。
func AttachedWindowDescendants(hwnd uintptr) []uintptr {
	return attachedWindows.descendants(RootWindowHandle(hwnd))
}

// DetachAttachedWindow 仅解除窗口的上游吸附关系，保留它自己的跟随窗口。
func DetachAttachedWindow(hwnd uintptr) {
	attachedWindows.detach(RootWindowHandle(hwnd))
}

// ClearAttachedWindowRelations 解除窗口作为跟随者或锚点建立的全部吸附关系。
func ClearAttachedWindowRelations(hwnd uintptr) {
	attachedWindows.remove(RootWindowHandle(hwnd))
}
