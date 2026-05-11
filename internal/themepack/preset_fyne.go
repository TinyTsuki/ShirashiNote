//go:build ignore

package themepack

import (
	"fyne.io/fyne/v2/theme"

	"vanilla.xin/shirashi/internal/model"
)

func ResolveVariant(pref model.ThemeVariantPref, app fyne.App) fyne.ThemeVariant {
	switch pref {
	case model.ThemeVariantLight:
		return theme.VariantLight
	case model.ThemeVariantDark:
		return theme.VariantDark
	default:
		if app.Settings().ThemeVariant() == theme.VariantDark {
			return theme.VariantDark
		}
		return theme.VariantLight
	}
}
