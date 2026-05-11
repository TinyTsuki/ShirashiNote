// region 十六进制颜色
package themepack

import (
	"encoding/hex"
	"strings"

	"image/color"
)

func ParseHexNRGBA(s string) color.NRGBA {
	s = strings.TrimSpace(strings.TrimPrefix(s, "#"))
	if len(s) != 6 {
		return color.NRGBA{A: 0xff}
	}
	var buf [3]byte
	if _, err := hex.Decode(buf[:], []byte(s)); err != nil {
		return color.NRGBA{A: 0xff}
	}
	return color.NRGBA{R: buf[0], G: buf[1], B: buf[2], A: 0xff}
}

func FormatHexRGB(c color.NRGBA) string {
	return strings.ToLower(hex.EncodeToString([]byte{c.R, c.G, c.B}))
}

// endregion 十六进制颜色
