// Package histlog is the history log: one JSON line appended for each change sitrep makes to its state, and none for a read. It is a record
// beside the files, which stay the source of truth, and nothing replays it. See docs/HISTORY-LOG.md.
package histlog

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// The operations a log records.
const (
	QueueAdd     = "queue.add"
	QueueRm      = "queue.rm"
	QueueEdit    = "queue.edit"
	QueueMove    = "queue.move"
	QueueReorder = "queue.reorder"
	Pin          = "pin"
	Unpin        = "unpin"
	Snooze       = "snooze"
	Unsnooze     = "unsnooze"
	Alias        = "alias"
	Prune        = "prune"
	SessionStart = "session.start"
	SessionEnd   = "session.end"
	Restore      = "restore"    // one entry for a whole restore: counts, and no item text
	AdoptLink    = "adopt.link" // adopt recorded that a session's conversation went on as another (id, dest)
)

// opList is every operation, in the order the constants are listed.
var opList = []string{QueueAdd, QueueRm, QueueEdit, QueueMove, QueueReorder, Pin, Unpin, Snooze, Unsnooze, Alias, Prune, SessionStart, SessionEnd, Restore, AdoptLink}

var ops = func() map[string]bool {
	m := map[string]bool{}
	for _, o := range opList {
		m[o] = true
	}
	return m
}()

// Ops are the operations a log records, for a list that offers them (completion).
func Ops() []string { return append([]string(nil), opList...) }

// KnownOp says whether op is one of the operations a log records.
func KnownOp(op string) bool { return ops[op] }

// maxLine bounds a line, so a single write stays small. An entry that cannot fit is dropped.
const maxLine = 4096

// maxFile bounds what a reader takes from one file.
const maxFile = 64 << 20

// Entry is one change. It describes the outcome, not the command: items are named by their text, and a position is a fact about the moment.
type Entry struct {
	Op   string
	ID   state.ID      // the session, or the inbox
	Text textsafe.Text // the item, the Objective or the name
	Old  textsafe.Text // queue.edit: the text before; alias: the name before
	From int           // queue.reorder: the position the item left
	To   int           // queue.reorder: the position it took
	Dest state.ID      // queue.move: the queue it went to, with ID as the queue it left
}

// Log writes entries to one host's files. The zero Log is off and writes nothing.
type Log struct {
	Dir   string // the state folder
	Host  string // the name of this host, as Host makes it
	On    bool
	MaxMB int // the size limit for both files together
	Days  int // the age limit
	Now   func() time.Time
}

// Host makes a name for a machine that is safe to store and show: letters, digits, underscore and hyphen, at most 64 of them.
func Host(name string) string {
	var b strings.Builder
	for _, r := range name {
		if b.Len() >= 64 {
			break
		}
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else if r != '.' || b.Len() > 0 {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 || b.String() == "inbox" {
		return "host"
	}
	return b.String()
}

func (l Log) logDir() string   { return filepath.Join(l.Dir, "log") }
func (l Log) current() string  { return filepath.Join(l.logDir(), "current.jsonl") }
func (l Log) previous() string { return filepath.Join(l.logDir(), "previous.jsonl") }
func (l Log) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

type line struct {
	E    string `json:"e"`
	T    string `json:"t"`
	Host string `json:"host"`
	ID   string `json:"id"`
	Op   string `json:"op"`
	Text string `json:"text,omitempty"`
	Old  string `json:"old,omitempty"`
	From int    `json:"from,omitempty"`
	To   int    `json:"to,omitempty"`
	Dest string `json:"dest,omitempty"`
}

// Record appends an entry. It is called after the change succeeded, and it never fails: on any error the entry is dropped (invariant 4).
func (l Log) Record(e Entry) {
	if !l.On || l.Host == "" || l.Dir == "" || !ops[e.Op] {
		return
	}
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return
	}
	ln := line{E: hex.EncodeToString(raw[:]), T: l.now().UTC().Format(time.RFC3339), Host: l.Host, ID: string(e.ID), Op: e.Op,
		Text: textsafe.Truncate(e.Text, 200).String(), Old: textsafe.Truncate(e.Old, 200).String(), From: e.From, To: e.To, Dest: string(e.Dest)}
	b := encode(ln)
	if len(b) > maxLine {
		ln.Old = ""
		b = encode(ln)
	}
	if len(b) > maxLine {
		return
	}
	if err := l.ensure(); err != nil {
		return
	}
	l.rollIfDue(int64(len(b)))
	f, err := os.OpenFile(l.current(), os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, state.FileMode)
	if err != nil {
		return
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() || fi.Sys().(*syscall.Stat_t).Nlink != 1 {
		return // a hard link is somebody else's file
	}
	_, _ = f.Write(b)
}

func encode(ln line) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if enc.Encode(ln) != nil {
		return nil
	}
	return buf.Bytes()
}

// ensure makes the folder, owner-only, and refuses a link or a file where it belongs.
func (l Log) ensure() error {
	if err := os.MkdirAll(l.Dir, state.DirMode); err != nil {
		return err
	}
	if err := os.Mkdir(l.logDir(), state.DirMode); err != nil && !os.IsExist(err) {
		return err
	}
	if fi, err := os.Lstat(l.logDir()); err != nil || !fi.IsDir() {
		return os.ErrInvalid
	}
	return nil
}

// rollIfDue renames current over previous when current has reached half of a limit: half of the size, or half of the age. It takes the lock
// for one try only, so a hook never waits, and looks again once it holds it. When the lock is busy the entry is appended anyway and a later
// call rolls.
func (l Log) rollIfDue(next int64) {
	if !l.due(next) {
		return
	}
	unlock, ok := state.TryLock(filepath.Join(l.logDir(), "lock"))
	if !ok {
		return
	}
	defer unlock()
	if l.due(next) {
		_ = os.Rename(l.current(), l.previous())
	}
}

func (l Log) due(next int64) bool {
	fi, err := os.Lstat(l.current())
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	maxMB, days := l.MaxMB, l.Days
	if maxMB < 1 {
		maxMB = 10
	}
	if days < 1 {
		days = 30
	}
	if fi.Size()+next > int64(maxMB)<<20/2 {
		return true
	}
	first, ok := l.firstTime()
	if !ok {
		return fi.Size() > 0 // a first line that is no entry cannot be aged, so the file is rolled and starts clean
	}
	return l.now().Sub(first) >= time.Duration(days)*24*time.Hour/2
}

// firstTime is the time of the first entry of current.
func (l Log) firstTime() (time.Time, bool) {
	b, err := state.ReadFile(l.current(), maxLine)
	if err != nil {
		return time.Time{}, false
	}
	first, _, _ := bytes.Cut(b, []byte("\n"))
	var ln struct {
		T string `json:"t"`
	}
	if json.Unmarshal(first, &ln) != nil {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, ln.T)
	return t, err == nil
}

// Item is an entry as a reader sees it. Every text in it has been made safe again, because the file is untrusted.
type Item struct {
	E    string
	Time time.Time
	Host string
	ID   state.ID
	Op   string
	Text textsafe.Text
	Old  textsafe.Text
	From int
	To   int
	Dest state.ID
}

// Query chooses what Read returns.
type Query struct {
	Host  string   // only this host; empty means every host in the folder
	ID    state.ID // only this queue or session (as a source or a destination); empty means all
	Op    string   // only this operation
	Since time.Time
	Days  int // entries older than this many days are ignored, whatever Since says
	Now   time.Time
	Limit int // the most recent this many, or all when below 1
}

// Read returns the entries that match, oldest first. A line that does not parse is skipped, which covers a torn last line, and a line whose
// entry id was already seen is a repeat and is dropped. It reads the previous file and then the current one.
func Read(dir string, q Query) []Item {
	cutoff := q.Since
	if q.Days > 0 {
		if c := q.Now.Add(-time.Duration(q.Days) * 24 * time.Hour); c.After(cutoff) {
			cutoff = c
		}
	}
	seen := map[string]bool{}
	var out []Item
	for _, name := range []string{"previous.jsonl", "current.jsonl"} {
		b, err := state.ReadFile(filepath.Join(dir, "log", name), maxFile)
		if err != nil {
			continue
		}
		for _, raw := range bytes.Split(b, []byte("\n")) {
			if len(raw) > maxLine {
				continue // no entry is this long
			}
			it, ok := parse(raw)
			if !ok || seen[it.E] {
				continue
			}
			seen[it.E] = true
			if !q.Now.IsZero() && it.Time.After(q.Now.Add(24*time.Hour)) {
				continue // from the future: a clock that was wrong, or a forged line
			}
			if it.Time.Before(cutoff) || q.Host != "" && it.Host != q.Host || q.Op != "" && it.Op != q.Op || q.ID != "" && it.ID != q.ID && it.Dest != q.ID {
				continue
			}
			out = append(out, it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	if q.Limit > 0 && len(out) > q.Limit {
		out = out[len(out)-q.Limit:]
	}
	return out
}

func parse(b []byte) (Item, bool) {
	var ln line
	if json.Unmarshal(b, &ln) != nil {
		return Item{}, false
	}
	t, err := time.Parse(time.RFC3339, ln.T)
	id, idErr := state.ParseID(ln.ID)
	if err != nil || idErr != nil || !ops[ln.Op] || ln.E == "" || len(ln.E) > 32 || Host(ln.Host) != ln.Host {
		return Item{}, false
	}
	var dest state.ID
	if ln.Dest != "" {
		if dest, err = state.ParseID(ln.Dest); err != nil {
			return Item{}, false
		}
	}
	return Item{E: textsafe.Clean(ln.E, 32).String(), Time: t, Host: ln.Host, ID: id, Op: ln.Op, Text: textsafe.Clean(ln.Text, 200), Old: textsafe.Clean(ln.Old, 200),
		From: ln.From, To: ln.To, Dest: dest}, true
}

// Clear removes the log files, each by its own path, and then the folder if that is now empty.
func (l Log) Clear() error {
	var first error
	if left, err := filepath.Glob(filepath.Join(l.logDir(), ".replace-*")); err == nil { // what a replace that was cut short left behind
		for _, p := range left {
			if fi, err := os.Lstat(p); err == nil && fi.Mode().IsRegular() {
				_ = os.Remove(p)
			}
		}
	}
	for _, p := range []string{l.current(), l.previous(), filepath.Join(l.logDir(), "lock")} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) && first == nil {
			first = err
		}
	}
	_ = os.Remove(l.logDir())
	return first
}

// Canonical reads the bytes of a log file that came from somewhere else, and writes them again the way this package writes a log: a line
// that is not valid JSON, that is too long, that has an operation or a host or an id this package does not know, or that repeats the id of an
// entry already kept, is dropped, and the text fields are cleaned and cut. What remains is made only from fields that this package has parsed,
// so nothing else of the original gets through. It says how many lines it kept and how many it dropped; an empty line is neither.
func Canonical(data []byte) (out []byte, kept, dropped int) {
	outs, kept, dropped := CanonicalAll(data)
	return outs[0], kept, dropped
}

// CanonicalAll is Canonical for several files that make one log (the previous and the current), in the order given: an entry id that one file
// has kept is dropped from the next, as the reader reads the two files as one.
func CanonicalAll(files ...[]byte) (outs [][]byte, kept, dropped int) {
	seen := map[string]bool{}
	for _, data := range files {
		var buf bytes.Buffer
		for _, raw := range bytes.Split(data, []byte("\n")) {
			raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf")) // a byte order mark at the start of a line is not part of the JSON
			if len(bytes.TrimSpace(raw)) == 0 {
				continue
			}
			if len(raw) > maxLine {
				dropped++
				continue
			}
			it, ok := parse(raw)
			if !ok || seen[it.E] {
				dropped++
				continue
			}
			ln := line{E: it.E, T: it.Time.UTC().Format(time.RFC3339), Host: it.Host, ID: string(it.ID), Op: it.Op,
				Text: it.Text.String(), Old: it.Old.String(), From: it.From, To: it.To, Dest: string(it.Dest)}
			b := encode(ln)
			if b == nil || len(b) > maxLine {
				dropped++
				continue
			}
			seen[it.E] = true
			buf.Write(b)
			kept++
		}
		outs = append(outs, buf.Bytes())
	}
	return outs, kept, dropped
}

// Check says whether the log folder can be used: it is made when it is not there, and a link or a file where it belongs is an error.
func (l Log) Check() error { return l.ensure() }

// Replace makes the two log files of this folder what the arguments are, under the log's lock: each is written to a temporary file in the
// log folder first, and only then are the two renamed, one after the other, so that a failure while writing leaves the log as it was. A nil
// argument removes that file. The caller has made the bytes with Canonical. An entry that another process appends while this runs may be lost,
// since appends do not take the lock.
func (l Log) Replace(current, previous []byte) error {
	if err := l.ensure(); err != nil {
		return err
	}
	unlock, err := state.Lock(filepath.Join(l.logDir(), "lock"))
	if err != nil {
		return err
	}
	defer unlock()
	type step struct{ path, tmp string }
	var steps []step
	cleanup := func(from int) {
		for _, s := range steps[from:] {
			if s.tmp != "" {
				os.Remove(s.tmp)
			}
		}
	}
	for _, f := range []struct {
		path string
		data []byte
	}{{l.previous(), previous}, {l.current(), current}} {
		st := step{path: f.path}
		if f.data != nil {
			tmp, err := os.CreateTemp(l.logDir(), ".replace-*")
			if err != nil {
				cleanup(0)
				return err
			}
			st.tmp = tmp.Name()
			_, werr := tmp.Write(f.data)
			cerr := tmp.Close()
			steps = append(steps, st)
			if werr != nil || cerr != nil {
				cleanup(0)
				return errors.Join(werr, cerr)
			}
			if err := os.Chmod(st.tmp, state.FileMode); err != nil {
				cleanup(0)
				return err
			}
			continue
		}
		steps = append(steps, st)
	}
	for i, s := range steps {
		var err error
		if s.tmp == "" {
			if err = os.Remove(s.path); os.IsNotExist(err) {
				err = nil
			}
		} else {
			err = os.Rename(s.tmp, s.path)
		}
		if err != nil {
			cleanup(i)
			return err
		}
	}
	return nil
}
