package windowplace

type SnapEdge uint8

const SnapEdgeNone SnapEdge = 0

const (
	SnapEdgeLeft SnapEdge = 1 << iota
	SnapEdgeRight
	SnapEdgeTop
	SnapEdgeBottom
)

type SnapResult struct {
	Rect       Rect
	ScreenEdge SnapEdge
	SnappedX   bool
	SnappedY   bool
	TargetX    int
	TargetY    int
}

type Insets struct {
	Left   int
	Top    int
	Right  int
	Bottom int
}

func (edge SnapEdge) Primary() SnapEdge {
	for _, candidate := range []SnapEdge{SnapEdgeLeft, SnapEdgeRight, SnapEdgeTop, SnapEdgeBottom} {
		if edge&candidate != 0 {
			return candidate
		}
	}
	return SnapEdgeNone
}

// SnapMove 吸附窗口位置，不改变窗口大小。屏幕边缘和中心线优先参与，其他窗口只在垂直或水平范围相交时参与。
func SnapMove(current, work Rect, targets []Rect, threshold int) SnapResult {
	return snapMove(current, work, targets, threshold, 0, false)
}

// SnapMoveWithTopInset 允许模拟标题栏之前的透明区域越过屏幕顶部，并确保标题栏本身不会越界。
func SnapMoveWithTopInset(current, work Rect, targets []Rect, threshold, topInset int) SnapResult {
	return snapMove(current, work, targets, threshold, max(0, topInset), true)
}

// ClampTopWithInset 允许标题栏之前的模拟区域越过顶部，但确保可拖动标题区域仍留在工作区内。
func ClampTopWithInset(current, work Rect, topInset int) Rect {
	topBoundary := work.Y - max(0, topInset)
	if current.Y < topBoundary {
		current.Y = topBoundary
	}
	return current
}

func snapMove(current, work Rect, targets []Rect, threshold, topInset int, clampTop bool) SnapResult {
	result := SnapResult{Rect: current, TargetX: -1, TargetY: -1}
	if threshold <= 0 || current.Width <= 0 || current.Height <= 0 || work.Width <= 0 || work.Height <= 0 {
		return result
	}

	bestX := threshold + 1
	bestY := threshold + 1
	considerX := func(position, distance int, edge SnapEdge, target int) {
		if distance > threshold || distance >= bestX || !fitsAxis(position, current.Width, work.X, work.Width) {
			return
		}
		bestX = distance
		result.Rect.X = position
		result.SnappedX = true
		result.TargetX = target
		result.ScreenEdge &^= SnapEdgeLeft | SnapEdgeRight
		result.ScreenEdge |= edge
	}
	topBoundary := work.Y - topInset
	verticalAvailable := work.Height + topInset
	considerY := func(position, distance int, edge SnapEdge, target int) {
		if distance > threshold || distance >= bestY || !fitsAxis(position, current.Height, topBoundary, verticalAvailable) {
			return
		}
		bestY = distance
		result.Rect.Y = position
		result.SnappedY = true
		result.TargetY = target
		result.ScreenEdge &^= SnapEdgeTop | SnapEdgeBottom
		result.ScreenEdge |= edge
	}

	workRight := work.X + work.Width
	workBottom := work.Y + work.Height
	considerX(work.X, abs(current.X-work.X), SnapEdgeLeft, -1)
	considerX(workRight-current.Width, abs(current.X+current.Width-workRight), SnapEdgeRight, -1)
	centerX := work.X + (work.Width-current.Width)/2
	considerX(centerX, abs(current.X-centerX), SnapEdgeNone, -1)
	considerY(topBoundary, abs(current.Y-topBoundary), SnapEdgeTop, -1)
	considerY(workBottom-current.Height, abs(current.Y+current.Height-workBottom), SnapEdgeBottom, -1)
	centerY := work.Y + (work.Height-current.Height)/2
	considerY(centerY, abs(current.Y-centerY), SnapEdgeNone, -1)

	for targetIndex, target := range targets {
		if target.Width <= 0 || target.Height <= 0 {
			continue
		}
		targetRight := target.X + target.Width
		targetBottom := target.Y + target.Height
		if rangesNear(current.Y, current.Height, target.Y, target.Height, threshold) {
			for _, position := range []int{target.X, targetRight - current.Width, target.X - current.Width, targetRight} {
				considerX(position, abs(current.X-position), SnapEdgeNone, targetIndex)
			}
		}
		if rangesNear(current.X, current.Width, target.X, target.Width, threshold) {
			for _, position := range []int{target.Y, targetBottom - current.Height, target.Y - current.Height, targetBottom} {
				considerY(position, abs(current.Y-position), SnapEdgeNone, targetIndex)
			}
		}
	}
	if clampTop && result.Rect.Y < topBoundary {
		result.Rect.Y = topBoundary
		result.SnappedY = true
		result.TargetY = -1
		result.ScreenEdge &^= SnapEdgeBottom
		result.ScreenEdge |= SnapEdgeTop
	}

	return result
}

func InsetRect(rect Rect, insets Insets) Rect {
	width := rect.Width - insets.Left - insets.Right
	height := rect.Height - insets.Top - insets.Bottom
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	return Rect{X: rect.X + insets.Left, Y: rect.Y + insets.Top, Width: width, Height: height}
}

func PositionOuterRect(outer Rect, insets Insets, surface Rect) Rect {
	outer.X = surface.X - insets.Left
	outer.Y = surface.Y - insets.Top
	return outer
}

func rangesNear(aStart, aLength, bStart, bLength, threshold int) bool {
	return aStart <= bStart+bLength+threshold && bStart <= aStart+aLength+threshold
}

func fitsAxis(position, length, origin, available int) bool {
	return (length >= available && position == origin) || (position >= origin && position+length <= origin+available)
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
