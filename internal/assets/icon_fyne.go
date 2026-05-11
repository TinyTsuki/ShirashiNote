//go:build ignore

package assets

func AppIcon() fyne.Resource {
	return fyne.NewStaticResource("icon.png", iconPNG)
}
