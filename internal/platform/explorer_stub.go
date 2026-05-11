//go:build !windows

package platform

import "errors"

func OpenExplorer(dir string) error {
	return errors.New("OpenExplorer: stub")
}
