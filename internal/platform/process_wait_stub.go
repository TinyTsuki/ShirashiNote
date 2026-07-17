//go:build !windows

package platform

import "time"

func WaitForProcessExit(_ int, _ time.Duration) { time.Sleep(300 * time.Millisecond) }
