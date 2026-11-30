package backup

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// LastFile is the record of the last backup that reached a folder: one line, the time in epoch seconds and the name of the archive. It
// is the one file that a backup writes in the state folder. A backup that failed writes nothing, so a job that has stopped shows as a record
// that gets older.
const LastFile = "last-backup"

// DefaultWarnDays is how old the last backup may be before sitrep says so, when SITREP_BACKUP_WARN does not say otherwise.
const DefaultWarnDays = 2

// Last is what the record says.
type Last struct {
	At   time.Time
	Name textsafe.Text
}

// RecordLast writes the record. The caller has made the archive, and says so only then.
func RecordLast(st state.Store, at time.Time, name string) error {
	return st.WriteFile(filepath.Join(st.Dir, LastFile), []byte(fmt.Sprintf("%d %s\n", at.Unix(), textsafe.Clean(name, 200))))
}

// ReadLast reads the record, if there is one that makes sense: a regular file that is not a link, a positive time and a name, all of it
// cleaned. A missing or broken file is no record.
func ReadLast(st state.Store) (Last, bool) {
	b, err := state.ReadFile(filepath.Join(st.Dir, LastFile), 4096)
	if err != nil {
		return Last{}, false
	}
	first, _, _ := strings.Cut(string(b), "\n")
	num, name, _ := strings.Cut(strings.TrimSpace(first), " ")
	n, err := strconv.ParseInt(num, 10, 64)
	if err != nil || n <= 0 || n > 1<<40 {
		return Last{}, false
	}
	return Last{At: time.Unix(n, 0).UTC(), Name: textsafe.Clean(name, 200)}, true
}

// Age is how long before now the backup was made; a record from the future (the clock moved back) is no age.
func (l Last) Age(now time.Time) time.Duration {
	if d := now.Sub(l.At); d > 0 {
		return d
	}
	return 0
}

// Stale says whether the record is older than warnDays days; 0 days turns the warning off.
func (l Last) Stale(now time.Time, warnDays int) bool {
	return warnDays > 0 && l.Age(now) > time.Duration(warnDays)*24*time.Hour
}

// Days is the age in whole days, for a short message.
func (l Last) Days(now time.Time) int { return int(l.Age(now) / (24 * time.Hour)) }

// Notice is the line that the status line shows when the last backup is too old: empty when no backup has ever been made (nobody is
// nagged who does not back up), when the warning is off, and when the backup is recent.
func Notice(st state.Store, warnDays int, now time.Time) string {
	l, ok := ReadLast(st)
	if !ok || !l.Stale(now, warnDays) {
		return ""
	}
	return fmt.Sprintf("Backup: the last one was %s ago (sitrep backup)", plural(l.Days(now), "day"))
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
