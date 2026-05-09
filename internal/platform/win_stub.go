//go:build !windows

package platform

import "xin.vanilla/shirashi/internal/model"

func ApplyHints(title string, mode model.WindowMode, clickThrough bool) error {
	return nil
}
