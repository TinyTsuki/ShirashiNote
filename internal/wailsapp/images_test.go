package wailsapp

import (
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestImagePreviewSourceValidation(t *testing.T) {
	for _, value := range []string{"/shirashi-data/images/todo/7/a.png", "https://example.com/a.webp", "http://localhost/image.jpg"} {
		if !validImagePreviewSource(value) {
			t.Fatalf("expected valid source %q", value)
		}
	}
	for _, value := range []string{"", "file:///secret.png", "javascript:alert(1)", "/shirashi-data/images/../shirashi.db"} {
		if validImagePreviewSource(value) {
			t.Fatalf("expected invalid source %q", value)
		}
	}
}

func TestUserDataAssetsExposeOnlyImageDirectory(t *testing.T) {
	root := t.TempDir()
	want := filepath.Join(root, "images", "todo", "7", "a.png")
	if got, ok := resolveUserDataAssetPath("/shirashi-data/images/todo/7/a.png", root); !ok || got != want {
		t.Fatalf("resolved = %q, %v; want %q, true", got, ok, want)
	}
	for _, value := range []string{"/shirashi-data/shirashi.db", "/shirashi-data/images/../shirashi.db", "/shirashi-data/%2e%2e/secret"} {
		if got, ok := resolveUserDataAssetPath(value, root); ok {
			t.Fatalf("resolved private path %q as %q", value, got)
		}
	}
}

func TestClipboardImageTypeAllowlist(t *testing.T) {
	for mime, extension := range map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp", "image/bmp": ".bmp"} {
		if got := imageExtension(mime); got != extension {
			t.Fatalf("imageExtension(%q) = %q", mime, got)
		}
	}
	if got := imageExtension("image/svg+xml"); got != "" {
		t.Fatalf("svg extension = %q", got)
	}
}

func TestClampImagePreviewDragBoundsKeepsTitleOnPointerScreen(t *testing.T) {
	work := application.Rect{X: 1920, Y: 80, Width: 1280, Height: 900}
	got := clampImagePreviewDragBounds(application.Rect{X: 2500, Y: 20, Width: 900, Height: 680}, work)
	if got.X != 2300 || got.Y != 80 {
		t.Fatalf("clamped preview bounds = %+v", got)
	}
}
