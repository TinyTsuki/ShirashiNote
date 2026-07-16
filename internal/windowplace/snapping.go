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
}

type Insets struct {
	Left   int
	Top    int
	Right  int
	Bottom int
}

type AxisSnapLock struct {
	Active   bool
	Position int
	Edge     SnapEdge
}

type SnapLock struct {
	X AxisSnapLock
	Y AxisSnapLock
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
	result := SnapResult{Rect: current}
	if threshold <= 0 || current.Width <= 0 || current.Height <= 0 || work.Width <= 0 || work.Height <= 0 {
		return result
	}

	bestX := threshold + 1
	bestY := threshold + 1
	considerX := func(position, distance int, edge SnapEdge) {
		if distance > threshold || distance >= bestX || !fitsAxis(position, current.Width, work.X, work.Width) {
			return
		}
		bestX = distance
		result.Rect.X = position
		result.SnappedX = true
		result.ScreenEdge &^= SnapEdgeLeft | SnapEdgeRight
		result.ScreenEdge |= edge
	}
	considerY := func(position, distance int, edge SnapEdge) {
		if distance > threshold || distance >= bestY || !fitsAxis(position, current.Height, work.Y, work.Height) {
			return
		}
		bestY = distance
		result.Rect.Y = position
		result.SnappedY = true
		result.ScreenEdge &^= SnapEdgeTop | SnapEdgeBottom
		result.ScreenEdge |= edge
	}

	workRight := work.X + work.Width
	workBottom := work.Y + work.Height
	considerX(work.X, abs(current.X-work.X), SnapEdgeLeft)
	considerX(workRight-current.Width, abs(current.X+current.Width-workRight), SnapEdgeRight)
	centerX := work.X + (work.Width-current.Width)/2
	considerX(centerX, abs(current.X-centerX), SnapEdgeNone)
	considerY(work.Y, abs(current.Y-work.Y), SnapEdgeTop)
	considerY(workBottom-current.Height, abs(current.Y+current.Height-workBottom), SnapEdgeBottom)
	centerY := work.Y + (work.Height-current.Height)/2
	considerY(centerY, abs(current.Y-centerY), SnapEdgeNone)

	for _, target := range targets {
		if target.Width <= 0 || target.Height <= 0 {
			continue
		}
		targetRight := target.X + target.Width
		targetBottom := target.Y + target.Height
		if rangesNear(current.Y, current.Height, target.Y, target.Height, threshold) {
			for _, position := range []int{target.X, targetRight - current.Width, target.X - current.Width, targetRight} {
				considerX(position, abs(current.X-position), SnapEdgeNone)
			}
		}
		if rangesNear(current.X, current.Width, target.X, target.Width, threshold) {
			for _, position := range []int{target.Y, targetBottom - current.Height, target.Y - current.Height, targetBottom} {
				considerY(position, abs(current.Y-position), SnapEdgeNone)
			}
		}
	}

	return result
}

// SnapMoveStable 在首次吸附后保留少量脱离余量，避免拖动时在阈值边界反复吸附与释放。
func SnapMoveStable(current, work Rect, targets []Rect, acquireThreshold, releaseThreshold int, lock SnapLock) (SnapResult, SnapLock) {
	if releaseThreshold < acquireThreshold {
		releaseThreshold = acquireThreshold
	}
	result := SnapMove(current, work, targets, acquireThreshold)

	if lock.X.Active && abs(current.X-lock.X.Position) <= releaseThreshold && fitsAxis(lock.X.Position, current.Width, work.X, work.Width) {
		result.Rect.X = lock.X.Position
		result.SnappedX = true
		result.ScreenEdge &^= SnapEdgeLeft | SnapEdgeRight
		result.ScreenEdge |= lock.X.Edge
	} else if result.SnappedX {
		lock.X = AxisSnapLock{Active: true, Position: result.Rect.X, Edge: result.ScreenEdge & (SnapEdgeLeft | SnapEdgeRight)}
	} else {
		lock.X = AxisSnapLock{}
	}

	if lock.Y.Active && abs(current.Y-lock.Y.Position) <= releaseThreshold && fitsAxis(lock.Y.Position, current.Height, work.Y, work.Height) {
		result.Rect.Y = lock.Y.Position
		result.SnappedY = true
		result.ScreenEdge &^= SnapEdgeTop | SnapEdgeBottom
		result.ScreenEdge |= lock.Y.Edge
	} else if result.SnappedY {
		lock.Y = AxisSnapLock{Active: true, Position: result.Rect.Y, Edge: result.ScreenEdge & (SnapEdgeTop | SnapEdgeBottom)}
	} else {
		lock.Y = AxisSnapLock{}
	}

	return result, lock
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
