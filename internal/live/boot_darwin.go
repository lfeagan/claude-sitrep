//go:build darwin

package live

import (
	"time"

	"golang.org/x/sys/unix"
)

// BootTime is when this system started.
func BootTime() (time.Time, bool) {
	tv, err := unix.SysctlTimeval("kern.boottime")
	if err != nil || tv.Sec <= 0 {
		return time.Time{}, false
	}
	return time.Unix(tv.Sec, int64(tv.Usec)*1000), true
}
