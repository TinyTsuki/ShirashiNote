package wailsapp

import (
	"testing"

	"vanilla.xin/shirashi/internal/model"
	"vanilla.xin/shirashi/internal/windowplace"
)

func TestWindowAssistStateReturnsConfiguredRevealMode(t *testing.T) {
	app := &App{assistWindows: map[string]*windowAssistState{
		"sticky-1": {hidden: true, edge: windowplace.SnapEdgeRight},
	}}

	settings := model.DefaultSettings()
	settings.EdgeRevealMode = model.EdgeRevealHover
	app.configureWindowAssist(settings)
	got := app.WindowAssistState("sticky-1")
	if !got.Hidden || got.Edge != "right" || got.RevealMode != string(model.EdgeRevealHover) {
		t.Fatalf("configured state = %+v", got)
	}

	settings.EdgeRevealMode = model.EdgeRevealMode("invalid")
	app.configureWindowAssist(settings)
	got = app.WindowAssistState("missing")
	if got.RevealMode != string(model.EdgeRevealClick) {
		t.Fatalf("normalized missing-window state = %+v", got)
	}
}
