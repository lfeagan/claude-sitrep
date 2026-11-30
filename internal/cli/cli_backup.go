package cli

import (
	"errors"
	"fmt"
	"io"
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
	const usage = "usage: sitrep backup [--no-log] <folder | ->"
	withLog, dest := true, ""
	for _, a := range args {
		switch {
		case a == "--no-log":
			withLog = false
		case dest == "" && (a == "-" || !strings.HasPrefix(a, "-")):
			dest = a
		default:
			return usageError(usage)
		}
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
	summary := fmt.Sprintf("%s, %s in the inbox, %s in the queues of %s", countOf(stats.Files, "file"), countOf(stats.InboxItems, "item"), countOf(stats.QueueItems, "item"), countOf(stats.Sessions, "session"))
	if toStdout {
		if err := write(e.Stdout); err != nil {
			return err
		}
		fmt.Fprintf(e.Stderr, "backed up %s\n", summary)
		return nil
	}
	res, err := backup.WriteFile(dest, backup.FileName(e.host(), now), backupTimeout, write)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.Stdout, "backed up %s\n%s (%d bytes)\n", summary, textsafe.Strip(res.Path), res.Size)
	if !res.ModeKept {
		fmt.Fprintln(e.Stderr, "sitrep: warning: the destination did not keep the mode 0600, so others may be able to read the archive; the queues and the Objectives in it are private")
	}
	return nil
}

func countOf(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
