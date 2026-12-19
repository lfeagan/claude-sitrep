//go:build !darwin && !linux

package live

import "time"

// BootTime is unknown here: only a registry that can be judged finds a crashed session.
func BootTime() (time.Time, bool) { return time.Time{}, false }
