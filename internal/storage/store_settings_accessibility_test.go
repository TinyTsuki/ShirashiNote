package storage

import (
	"context"
	"path/filepath"
	"testing"

	"vanilla.xin/shirashi/internal/model"
)

func TestAccessibilitySettingsRoundTrip(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	settings := model.DefaultSettings()
	settings.UIScale = 135
	settings.UIFontSize = 16
	settings.ShowDailyQuote = false
	settings.WindowSnapEnabled = true
	settings.DockEdgeAutoHideEnabled = true
	settings.StickyEdgeAutoHideEnabled = false
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	got, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.UIScale != 135 || got.UIFontSize != 16 || got.ShowDailyQuote || !got.WindowSnapEnabled || !got.DockEdgeAutoHideEnabled || got.StickyEdgeAutoHideEnabled {
		t.Fatalf("round trip = scale %d font %d quote %v snap %v dock %v sticky %v", got.UIScale, got.UIFontSize, got.ShowDailyQuote, got.WindowSnapEnabled, got.DockEdgeAutoHideEnabled, got.StickyEdgeAutoHideEnabled)
	}
}

func TestLegacyEdgeAutoHideSettingMigratesToBothWindowKinds(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "legacy-settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.db.ExecContext(ctx, `INSERT INTO settings(k,v) VALUES('edge_auto_hide_enabled','true') ON CONFLICT(k) DO UPDATE SET v=excluded.v`); err != nil {
		t.Fatal(err)
	}
	got, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !got.DockEdgeAutoHideEnabled || !got.StickyEdgeAutoHideEnabled {
		t.Fatalf("legacy migration = dock %v sticky %v", got.DockEdgeAutoHideEnabled, got.StickyEdgeAutoHideEnabled)
	}
}
