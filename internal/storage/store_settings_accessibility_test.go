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
	settings.EdgeRevealMode = model.EdgeRevealHover
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	got, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.UIScale != 135 || got.UIFontSize != 16 || got.ShowDailyQuote || !got.WindowSnapEnabled || !got.DockEdgeAutoHideEnabled || got.StickyEdgeAutoHideEnabled || got.EdgeRevealMode != model.EdgeRevealHover {
		t.Fatalf("round trip = scale %d font %d quote %v snap %v dock %v sticky %v reveal %q", got.UIScale, got.UIFontSize, got.ShowDailyQuote, got.WindowSnapEnabled, got.DockEdgeAutoHideEnabled, got.StickyEdgeAutoHideEnabled, got.EdgeRevealMode)
	}
}

func TestEdgeRevealModeNormalizesOnSaveAndReplace(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "edge-reveal-settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	settings := model.DefaultSettings()
	settings.EdgeRevealMode = model.EdgeRevealMode("invalid")
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	got, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.EdgeRevealMode != model.EdgeRevealClick {
		t.Fatalf("invalid saved mode = %q, want %q", got.EdgeRevealMode, model.EdgeRevealClick)
	}

	settings.EdgeRevealMode = model.EdgeRevealHover
	if err := store.ReplaceAllData(ctx, settings, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err = store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.EdgeRevealMode != model.EdgeRevealHover {
		t.Fatalf("replaced mode = %q, want %q", got.EdgeRevealMode, model.EdgeRevealHover)
	}

	if _, err := store.db.ExecContext(ctx, `UPDATE settings SET v='unknown' WHERE k='edge_reveal_mode'`); err != nil {
		t.Fatal(err)
	}
	got, err = store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.EdgeRevealMode != model.EdgeRevealClick {
		t.Fatalf("invalid persisted mode = %q, want %q", got.EdgeRevealMode, model.EdgeRevealClick)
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

func TestStickyEdgeAutoHideDefaultsOnAndPreservesExplicitOptOut(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "sticky-default-settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	got, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !got.StickyEdgeAutoHideEnabled {
		t.Fatal("missing sticky auto-hide setting should use the enabled default")
	}
	if _, err := store.db.ExecContext(ctx, `INSERT INTO settings(k,v) VALUES('sticky_edge_auto_hide_enabled','false') ON CONFLICT(k) DO UPDATE SET v=excluded.v`); err != nil {
		t.Fatal(err)
	}
	got, err = store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.StickyEdgeAutoHideEnabled {
		t.Fatal("an explicit sticky auto-hide opt-out must survive migration")
	}
}

func TestLegacyDisabledEdgeAutoHideRemainsDisabled(t *testing.T) {
	ctx := context.Background()
	store, err := Open(filepath.Join(t.TempDir(), "legacy-disabled-edge-settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.db.ExecContext(ctx, `INSERT INTO settings(k,v) VALUES('edge_auto_hide_enabled','false') ON CONFLICT(k) DO UPDATE SET v=excluded.v`); err != nil {
		t.Fatal(err)
	}
	got, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.DockEdgeAutoHideEnabled || got.StickyEdgeAutoHideEnabled {
		t.Fatalf("legacy disabled auto-hide must remain disabled: dock %v sticky %v", got.DockEdgeAutoHideEnabled, got.StickyEdgeAutoHideEnabled)
	}
}
