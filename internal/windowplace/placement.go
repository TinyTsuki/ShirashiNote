package windowplace

type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

type Size struct {
	Width  int
	Height int
}

type Point struct {
	X int
	Y int
}

func Center(work Rect, size Size) Point {
	return Clamp(work, size, Point{
		X: work.X + (work.Width-size.Width)/2,
		Y: work.Y + (work.Height-size.Height)/2,
	})
}

func BottomRight(work Rect, size Size, margin int) Point {
	return Clamp(work, size, Point{
		X: work.X + work.Width - size.Width - margin,
		Y: work.Y + work.Height - size.Height - margin,
	})
}

func ScreenContainingPoint(screens []Rect, point Point) (Rect, bool) {
	for _, screen := range screens {
		if point.X >= screen.X && point.X < screen.X+screen.Width &&
			point.Y >= screen.Y && point.Y < screen.Y+screen.Height {
			return screen, true
		}
	}
	return Rect{}, false
}

func NearPoint(work Rect, size Size, point, offset Point) Point {
	return Clamp(work, size, Point{
		X: point.X - offset.X,
		Y: point.Y - offset.Y,
	})
}

func Clamp(work Rect, size Size, point Point) Point {
	return Point{
		X: clampAxis(work.X, work.Width, size.Width, point.X),
		Y: clampAxis(work.Y, work.Height, size.Height, point.Y),
	}
}

func clampAxis(origin, available, length, value int) int {
	if length >= available {
		return origin
	}
	return min(max(value, origin), origin+available-length)
}
