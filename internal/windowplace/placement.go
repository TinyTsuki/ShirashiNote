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
