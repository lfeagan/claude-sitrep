//go:build linux

package live

import (
	"os"
	"time"
)

// BootTime is when this system started, from the btime line of /proc/stat.
func BootTime() (time.Time, bool) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}, false
	}
	return parseBtime(string(b))
}
