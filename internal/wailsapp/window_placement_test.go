package wailsapp

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type fakeScreenOwner struct {
	screen *application.Screen
	err    error
}

func (f fakeScreenOwner) GetScreen() (*application.Screen, error) {
	return f.screen, f.err
}

type fakePlaceableWindow struct {
	width  int
	height int
	x      int
	y      int
}

func (f *fakePlaceableWindow) Size() (int, int) {
	return f.width, f.height
}

func (f *fakePlaceableWindow) SetPosition(x, y int) {
	f.x = x
	f.y = y
}

func TestScreenFromOwnerPrefersOwner(t *testing.T) {
	ownerScreen := &application.Screen{ID: "owner"}
	fallback := &application.Screen{ID: "fallback"}

	got := screenFromOwner(fakeScreenOwner{screen: ownerScreen}, fallback)

	if got != ownerScreen {
		t.Fatalf("screenFromOwner() = %p, want owner screen %p", got, ownerScreen)
	}
}

func TestScreenFromOwnerFallsBackAfterError(t *testing.T) {
	fallback := &application.Screen{ID: "fallback"}

	got := screenFromOwner(fakeScreenOwner{err: errors.New("screen unavailable")}, fallback)

	if got != fallback {
		t.Fatalf("screenFromOwner() = %p, want fallback %p", got, fallback)
	}
}

func TestPlaceOnScreenCentersInNegativeWorkArea(t *testing.T) {
	screen := &application.Screen{
		WorkArea: application.Rect{X: -1920, Y: -80, Width: 1920, Height: 1040},
	}
	win := &fakePlaceableWindow{width: 560, height: 620}

	placeOnScreen(win, screen, placementCenter)

	if win.x != -1240 || win.y != 130 {
		t.Fatalf("position = (%d, %d), want (-1240, 130)", win.x, win.y)
	}
}

func TestPlaceOnScreenBottomRight(t *testing.T) {
	screen := &application.Screen{
		WorkArea: application.Rect{X: 100, Y: 50, Width: 1600, Height: 860},
	}
	win := &fakePlaceableWindow{width: 360, height: 112}

	placeOnScreen(win, screen, placementBottomRight)

	if win.x != 1316 || win.y != 774 {
		t.Fatalf("position = (%d, %d), want (1316, 774)", win.x, win.y)
	}
}
