package assets

import _ "embed"

//go:embed icon.png
var iconPNG []byte

func AppIconBytes() []byte {
	return iconPNG
}
