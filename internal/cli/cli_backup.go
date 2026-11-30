package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/backup"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
	"github.com/lfeagan/claude-sitrep/internal/version"
)

// backupTimeout is how long the write of an archive may take: a share that is not answering would otherwise hold the command for ever.
var backupTimeout = 60 * time.Second

// cmdBackup writes the queues, the inbox, the names and notes of sessions and the history log to an archive in a folder, or to standard
// output. It changes nothing in the state folder.
func cmdBackup(e Env, args []string) error {
	const usage = "usage: sitrep backup [--no-log] <folder | ->  or  sitrep backup --last"
	withLog, dest, last := true, "", false
	for _, a := range args {
		switch {
		case a == "--last":
			last = true
		case a == "--no-log":
			withLog = false
		case dest == "" && (a == "-" || !strings.HasPrefix(a, "-")):
			dest = a
		default:
			return usageError(usage)
		}
	}
	if last {
		if dest != "" || !withLog {
			return usageError(usage)
		}
		return lastBackup(e)
	}
	if dest == "" {
		return usageError(usage)
	}
	toStdout := dest == "-"
	if toStdout && e.TermSize != nil {
		if _, _, ok := e.TermSize(); ok {
			return errors.New("standard output is a terminal: an archive is binary, so redirect it to a file or a pipe")
		}
	}
	files, stats, err := backup.Collect(e.store(), withLog)
	if err != nil {
		return err
	}
	for _, s := range stats.Skipped {
		fmt.Fprintf(e.Stderr, "sitrep: not saved, %s\n", textsafe.Strip(s))
	}
	now := e.Clock.Now()
	m := backup.NewManifest(files, version.Version, e.host(), now)
	write := func(w io.Writer) error { return backup.Write(w, m, files, now) }
	summary := fmt.Sprintf("%s: %s in the inbox, %s in session queues, %s; history log: %s, sitrep.conf: %s", countOf(stats.Files, "file"), countOf(stats.InboxItems, "item"), countOf(stats.QueueItems, "item"), countOf(stats.Sessions, "session"), yesNo(stats.HasLog), yesNo(stats.HasConf))
	if toStdout {
		if err := write(e.Stdout); err != nil {
			return err
		}
		fmt.Fprintf(e.Stderr, "backed up %s\n", summary)
		return skipped(stats)
	}
	res, err := backup.WriteFile(dest, backup.FileName(e.host(), now), backupTimeout, write)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.Stdout, "backed up %s\n%s (%d bytes)\n", summary, textsafe.Strip(res.Path), res.Size)
	if len(stats.Skipped) == 0 { // an archive that is missing something is not the last backup to be trusted
		if err := backup.RecordLast(e.store(), now, filepath.Base(res.Path)); err != nil { // the archive is made: only the warning that it is old is at stake
			fmt.Fprintf(e.Stderr, "sitrep: the backup is made, but its time could not be recorded: %v\n", err)
		}
	}
	if !res.ModeKept {
		fmt.Fprintln(e.Stderr, "sitrep: warning: the destination did not keep the mode 0600, so others may be able to read the archive; the queues and the Objectives in it are private")
	}
	return skipped(stats)
}

// skipped is the end of a backup that left something out: the archive was made, and the exit status says it is not whole, for a job that
// has no one to read the lines above.
func skipped(stats backup.Stats) error {
	if n := len(stats.Skipped); n > 0 {
		return fmt.Errorf("the archive is made, but %s could not be saved (see above), so it is not whole", countOf(n, "file"))
	}
	return nil
}

func countOf(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// lastBackup says when the last backup was made. Its exit status is a health check for a script: 0 when there is a backup that is not older
// than SITREP_BACKUP_WARN days, 1 when there is none or it is.
func lastBackup(e Env) error {
	l, ok := backup.ReadLast(e.store())
	if !ok {
		fmt.Fprintln(e.Stdout, "no backup has been made on this machine")
		return exitError(1)
	}
	now := e.Clock.Now()
	days := e.conf().BackupWarnDays()
	age := "less than a day"
	if d := l.Days(now); d >= 1 {
		age = countOf(d, "day")
	}
	fmt.Fprintf(e.Stdout, "last backup: %s, %s ago, %s\n", l.At.Format(time.RFC3339), age, l.Name)
	if l.Stale(now, days) {
		fmt.Fprintf(e.Stdout, "that is more than %s: make another\n", countOf(days, "day"))
		return exitError(1)
	}
	return nil
}
