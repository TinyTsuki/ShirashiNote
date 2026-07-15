package windowplace

import "testing"

func TestCenter(t *testing.T) {
	tests := []struct {
		name string
		work Rect
		size Size
		want Point
	}{
		{
			name: "primary screen",
			work: Rect{X: 0, Y: 0, Width: 1920, Height: 1040},
			size: Size{Width: 560, Height: 620},
			want: Point{X: 680, Y: 210},
		},
		{
			name: "left screen",
			work: Rect{X: -1920, Y: 0, Width: 1920, Height: 1040},
			size: Size{Width: 560, Height: 620},
			want: Point{X: -1240, Y: 210},
		},
		{
			name: "upper screen",
			work: Rect{X: 0, Y: -1080, Width: 1920, Height: 1040},
			size: Size{Width: 440, Height: 220},
			want: Point{X: 740, Y: -670},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Center(tt.work, tt.size); got != tt.want {
				t.Fatalf("Center() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestBottomRight(t *testing.T) {
	work := Rect{X: -1600, Y: 0, Width: 1600, Height: 860}
	size := Size{Width: 360, Height: 112}
	want := Point{X: -384, Y: 724}

	if got := BottomRight(work, size, 24); got != want {
		t.Fatalf("BottomRight() = %+v, want %+v", got, want)
	}
}

func TestClamp(t *testing.T) {
	tests := []struct {
		name  string
		work  Rect
		size  Size
		point Point
		want  Point
	}{
		{
			name:  "keeps window inside work area",
			work:  Rect{X: 100, Y: 50, Width: 800, Height: 600},
			size:  Size{Width: 300, Height: 200},
			point: Point{X: 850, Y: 620},
			want:  Point{X: 600, Y: 450},
		},
		{
			name:  "anchors oversized window at work area origin",
			work:  Rect{X: -1280, Y: 40, Width: 1280, Height: 720},
			size:  Size{Width: 1400, Height: 800},
			point: Point{X: -900, Y: 100},
			want:  Point{X: -1280, Y: 40},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Clamp(tt.work, tt.size, tt.point); got != tt.want {
				t.Fatalf("Clamp() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestScreenContainingPointSupportsNegativeCoordinates(t *testing.T) {
	screens := []Rect{
		{X: 0, Y: 0, Width: 1920, Height: 1040},
		{X: -1600, Y: -120, Width: 1600, Height: 900},
	}

	got, ok := ScreenContainingPoint(screens, Point{X: -640, Y: 80})

	if !ok || got != screens[1] {
		t.Fatalf("ScreenContainingPoint() = (%+v, %v), want (%+v, true)", got, ok, screens[1])
	}
}

func TestNearPointClampsStickyToWorkArea(t *testing.T) {
	work := Rect{X: -1600, Y: -120, Width: 1600, Height: 900}
	size := Size{Width: 320, Height: 260}

	got := NearPoint(work, size, Point{X: -10, Y: 760}, Point{X: 24, Y: 24})
	want := Point{X: -320, Y: 520}

	if got != want {
		t.Fatalf("NearPoint() = %+v, want %+v", got, want)
	}
}
