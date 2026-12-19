package live

import (
	"strconv"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/transcript"
)

// Crashed says whether a session stopped without saying so (docs/RESUME.md): its word is working or waiting, it is not in the registry, and
// either the registry can be judged or the session last changed before the system started. The registry is judged only while one session
// is live in it, and right after a reboot none is, so the boot time is the other test. The registry lags a start and a /clear, so it counts
// only after Grace, as for Dead. A boot time that cannot be read is the zero time.
func Crashed(set Set, id, word string, changed, now int64, boot time.Time) bool {
	if word != "working" && word != "waiting" {
		return false
	}
	if set.Has(id) {
		return false
	}
	return set.OK && now-changed > Grace || (!boot.IsZero() && changed < boot.Unix())
}

// Resumable says that a Crashed Session is one to resume as it is: it has a transcript, and no resume moved its conversation to another id,
// which is the one to resume instead. sitrep resume --crashed and the listing's count both ask this, so that they agree.
func Resumable(configDir, id string) bool {
	if transcript.Find(configDir, id) == "" {
		return false
	}
	_, moved := ContinuedIn(configDir, id)
	return !moved
}

// parseBtime reads the btime line of /proc/stat.
func parseBtime(stat string) (time.Time, bool) {
	for _, l := range strings.Split(stat, "\n") {
		if rest, ok := strings.CutPrefix(l, "btime "); ok {
			if n, err := strconv.ParseInt(strings.TrimSpace(rest), 10, 64); err == nil && n > 0 {
				return time.Unix(n, 0), true
			}
		}
	}
	return time.Time{}, false
}
