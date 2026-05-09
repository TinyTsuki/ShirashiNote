package model

type WindowMode string

const (
	WindowModeNormal  WindowMode = "normal"
	WindowModeTop     WindowMode = "topmost"
	WindowModeDesktop WindowMode = "desktop"
)

type Settings struct {
	ThemePrimaryHex string
	WindowMode      WindowMode
	ClickThrough    bool
}

func DefaultSettings() Settings {
	return Settings{
		ThemePrimaryHex: "#5B8C5A",
		WindowMode:      WindowModeNormal,
		ClickThrough:    false,
	}
}
