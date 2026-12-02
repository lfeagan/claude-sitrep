// Package queue holds the work queues: one file per session and one for the inbox, a line per item. Its functions return typed errors, so
// the command line and the dashboard can say the same thing in their own way.
package queue

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/histlog"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// MaxItem is the longest item, in characters: long enough for a report that one session passes to another (docs/QUEUE-LENGTH.md). An item is
// one line; text with paragraphs is a Report.
const MaxItem = 4000

// MaxTyped is the longest text a person types into a line, and the longest Objective: a + prompt, a line of the dashboard, a pin.
const MaxTyped = 200

// Label is the short name of a queue: "inbox", or the first four characters of a session id.
func Label(id state.ID) string {
	if id == state.Inbox || len(id) <= 4 {
		return string(id)
	}
	return string(id[:4])
}

// LabelFor is the name a person is shown for a queue: the session's alias when it has one, and Label otherwise.
func LabelFor(st state.Store, id state.ID) string {
	if a := st.Alias(id); a != "" {
		return a
	}
	return Label(id)
}

// ChangedError says the queue is no longer what the caller saw.
type ChangedError struct{ ID state.ID }

func (e *ChangedError) Error() string {
	return fmt.Sprintf("queue changed; run 'sitrep ls %s'", Label(e.ID))
}

// NoItemError says there is no item at that position.
type NoItemError struct {
	ID state.ID
	N  int
}

func (e *NoItemError) Error() string { return fmt.Sprintf("no item %d on %s", e.N, Label(e.ID)) }

// RangeError says a position is past the end of the queue.
type RangeError struct {
	ID    state.ID
	Count int
}

func (e *RangeError) Error() string { return fmt.Sprintf("%s has %d items", Label(e.ID), e.Count) }

// ErrEmpty says the queue has no items.
var ErrEmpty = errors.New("queue empty")

// ErrBlank says the text to queue holds nothing.
var ErrBlank = errors.New("nothing to queue")

// MaxFileBytes is how large a queue file may grow by adding: the reader keeps 8 MiB, and a file past that would lose its end the next time
// it is rewritten.
const MaxFileBytes = 4 << 20

// ErrFull says a queue file has reached MaxFileBytes.
var ErrFull = errors.New("queue full: remove some items first")

// Queue is the set of queues in a state folder. Log records each change once it has succeeded; the zero Log is off.
type Queue struct {
	Store state.Store
	Log   histlog.Log
}

func (q Queue) file(id state.ID) string { return q.Store.Path(id, "queue") }

// lines reads the raw lines of a queue; a missing file is an empty queue.
func (q Queue) lines(id state.ID) ([]string, error) {
	b, err := state.ReadFile(q.file(id), 8<<20)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	s := strings.TrimSuffix(string(b), "\n")
	if s == "" && len(b) == 0 {
		return nil, nil
	}
	return strings.Split(s, "\n"), nil
}

func (q Queue) write(id state.ID, lines []string) error {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return q.Store.WriteFile(q.file(id), []byte(b.String()))
}

// Count is the number of non-empty lines.
func (q Queue) Count(id state.ID) int {
	lines, _ := q.lines(id)
	n := 0
	for _, l := range lines {
		if l != "" {
			n++
		}
	}
	return n
}

// same compares two items the way the JSON seen by a program does: trailing spaces do not count.
func same(a, b string) bool { return strings.TrimRight(a, " ") == strings.TrimRight(b, " ") }

// item is line n (1-based), which must hold text. When guard is set it must also be the text the caller saw.
func (q Queue) item(id state.ID, lines []string, n int, guard *string) (string, error) {
	if n < 1 || n > len(lines) || lines[n-1] == "" {
		return "", &NoItemError{ID: id, N: n}
	}
	if guard != nil && !same(lines[n-1], *guard) {
		return "", &ChangedError{ID: id}
	}
	return lines[n-1], nil
}

// lock takes the lock every change to a queue takes, so that an append, a removal, a move and a reorder cannot lose one another's work. One
// lock covers the whole folder, which keeps a move between two queues free of ordering problems.
func (q Queue) lock() (func(), error) {
	return q.Store.Lock()
}

// Add appends an item and returns how many items the queue now holds.
func (q Queue) Add(id state.ID, text textsafe.Text) (int, error) {
	if strings.TrimSpace(text.String()) == "" {
		return 0, ErrBlank
	}
	if err := q.Store.Ensure(); err != nil {
		return 0, err
	}
	unlock, err := q.lock()
	if err != nil {
		return 0, err
	}
	defer unlock()
	if err := q.append(id, text.String()); err != nil {
		return 0, err
	}
	q.Log.Record(histlog.Entry{Op: histlog.QueueAdd, ID: id, Text: text})
	return q.Count(id), nil
}

// Put replaces the first item that same says is the same as text, or else appends text, in one hold of the lock, so that two runs at once
// leave one item. It says whether it replaced one, and returns how many items the queue holds. The queue's folder must be there: Put makes
// no session.
func (q Queue) Put(id state.ID, text textsafe.Text, same func(item string) bool) (replaced bool, n int, err error) {
	if strings.TrimSpace(text.String()) == "" {
		return false, 0, ErrBlank
	}
	if !q.hasFolder(id) {
		return false, 0, ErrNoSession
	}
	unlock, err := q.lock()
	if err != nil {
		return false, 0, err
	}
	defer unlock()
	lines, err := q.lines(id)
	if err != nil {
		return false, 0, err
	}
	for i, l := range lines {
		if l == "" || !same(l) {
			continue
		}
		if l != text.String() {
			out := append([]string(nil), lines...)
			out[i] = text.String()
			if err := q.write(id, out); err != nil {
				return false, 0, err
			}
			q.Log.Record(histlog.Entry{Op: histlog.QueueEdit, ID: id, Text: text, Old: textsafe.Strip(l)})
		}
		return true, q.Count(id), nil
	}
	if err := q.append(id, text.String()); err != nil {
		return false, 0, err
	}
	q.Log.Record(histlog.Entry{Op: histlog.QueueAdd, ID: id, Text: text})
	return false, q.Count(id), nil
}

func (q Queue) append(id state.ID, item string) error {
	if err := q.Store.EnsureSession(id); err != nil {
		return err
	}
	f, err := state.OpenRegular(q.file(id), os.O_WRONLY|os.O_APPEND|os.O_CREATE, state.FileMode)
	if err != nil {
		return err
	}
	// the reader keeps at most 8 MiB, so a longer file would lose its end at the next rewrite
	if fi, err := f.Stat(); err == nil && fi.Size() >= MaxFileBytes {
		f.Close()
		return ErrFull
	}
	if _, err := f.WriteString(item + "\n"); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Remove takes item n out and returns it.
func (q Queue) Remove(id state.ID, n int, guard *string) (textsafe.Text, error) {
	unlock, err := q.lock()
	if err != nil {
		return textsafe.Text{}, err
	}
	defer unlock()
	lines, err := q.lines(id)
	if err != nil {
		return textsafe.Text{}, err
	}
	if len(lines) == 0 {
		return textsafe.Text{}, ErrEmpty
	}
	it, err := q.item(id, lines, n, guard)
	if err != nil {
		return textsafe.Text{}, err
	}
	if err := q.write(id, append(lines[:n-1:n-1], lines[n:]...)); err != nil {
		return textsafe.Text{}, err
	}
	q.Log.Record(histlog.Entry{Op: histlog.QueueRm, ID: id, Text: textsafe.Strip(it)})
	return textsafe.Strip(it), nil
}

// Edit replaces the text of item n and returns the text it had. The item keeps its place.
func (q Queue) Edit(id state.ID, n int, text textsafe.Text, guard *string) (textsafe.Text, error) {
	if strings.TrimSpace(text.String()) == "" {
		return textsafe.Text{}, ErrBlank
	}
	unlock, err := q.lock()
	if err != nil {
		return textsafe.Text{}, err
	}
	defer unlock()
	lines, err := q.lines(id)
	if err != nil {
		return textsafe.Text{}, err
	}
	if len(lines) == 0 {
		return textsafe.Text{}, ErrEmpty
	}
	it, err := q.item(id, lines, n, guard)
	if err != nil {
		return textsafe.Text{}, err
	}
	out := append([]string(nil), lines...)
	out[n-1] = text.String()
	size := 0
	for _, l := range out {
		size += len(l) + 1
	}
	if size > MaxFileBytes && len(text.String()) > len(it) { // a longer item would carry the file past what a backup and a reader take
		return textsafe.Text{}, ErrFull
	}
	if err := q.write(id, out); err != nil {
		return textsafe.Text{}, err
	}
	q.Log.Record(histlog.Entry{Op: histlog.QueueEdit, ID: id, Text: text, Old: textsafe.Strip(it)})
	return textsafe.Strip(it), nil
}

// Reorder moves item from to position to, and returns the item.
func (q Queue) Reorder(id state.ID, from, to int, guard *string) (textsafe.Text, error) {
	unlock, err := q.lock()
	if err != nil {
		return textsafe.Text{}, err
	}
	defer unlock()
	lines, err := q.lines(id)
	if err != nil {
		return textsafe.Text{}, err
	}
	count := q.Count(id)
	if from < 1 || to < 1 || from > count || to > count {
		return textsafe.Text{}, &RangeError{ID: id, Count: count}
	}
	it, err := q.item(id, lines, from, guard)
	if err != nil {
		return textsafe.Text{}, err
	}
	rest := append(lines[:from-1:from-1], lines[from:]...)
	out := append(rest[:to-1:to-1], append([]string{it}, rest[to-1:]...)...)
	if err := q.write(id, out); err != nil {
		return textsafe.Text{}, err
	}
	if from != to {
		q.Log.Record(histlog.Entry{Op: histlog.QueueReorder, ID: id, Text: textsafe.Strip(it), From: from, To: to})
	}
	return textsafe.Strip(it), nil
}

// Move hands item n from one queue to the end of another and returns it. The item reaches the destination before it leaves the source, so
// a failure can leave a duplicate but never lose it.
func (q Queue) Move(from, to state.ID, n int, guard *string) (textsafe.Text, error) {
	if err := q.Store.Ensure(); err != nil {
		return textsafe.Text{}, err
	}
	unlock, err := q.lock()
	if err != nil {
		return textsafe.Text{}, err
	}
	defer unlock()
	lines, err := q.lines(from)
	if err != nil {
		return textsafe.Text{}, err
	}
	it, err := q.item(from, lines, n, guard)
	if err != nil {
		return textsafe.Text{}, err
	}
	if err := q.Store.Ensure(); err != nil {
		return textsafe.Text{}, err
	}
	if err := q.append(to, it); err != nil {
		return textsafe.Text{}, fmt.Errorf("could not queue on %s", Label(to))
	}
	if err := q.write(from, append(lines[:n-1:n-1], lines[n:]...)); err != nil {
		return textsafe.Text{}, fmt.Errorf("could not update %s", Label(from))
	}
	q.Log.Record(histlog.Entry{Op: histlog.QueueMove, ID: from, Dest: to, Text: textsafe.Strip(it)})
	return textsafe.Strip(it), nil
}

// ErrNoSession says a bulk change was asked for a session that has no folder here. Merge and Replace never make one: a session exists
// because a hook saw it, and a restore must not invent one.
var ErrNoSession = errors.New("no such session")

// MergeResult says what a merge did. Items that were blank are in none of the counts.
type MergeResult struct {
	Added    int // appended to the queue
	Skipped  int // already in the queue, by text and by number
	NotAdded int // left out because the queue file reached MaxFileBytes
}

// hasFolder says whether the queue's folder is there: the state folder for the inbox, a real folder for a session. A link is no folder.
func (q Queue) hasFolder(id state.ID) bool {
	if id == state.Inbox {
		return true
	}
	fi, err := os.Lstat(q.Store.SessionDir(id))
	return err == nil && fi.IsDir()
}

// Missing says which of items a queue that holds have lacks, in the order given, and how many were there already. Items are compared by text
// with the rule of the JSON (trailing spaces do not count), and by number: when have holds "x" once and items holds it twice, one is missing.
// Blank items are in neither count. Merge adds exactly these, and a plan that shows what a merge would add uses the same function.
func Missing(have []string, items []textsafe.Text) (add []textsafe.Text, skipped int) {
	idx, skipped := MissingAt(have, items)
	for _, i := range idx {
		add = append(add, items[i])
	}
	return add, skipped
}

// MissingAt is Missing, giving the positions in items of the ones that are missing, for a caller that knows where each came from.
func MissingAt(have []string, items []textsafe.Text) (idx []int, skipped int) {
	count := map[string]int{}
	for _, l := range have {
		if l != "" {
			count[strings.TrimRight(l, " \r")]++ // a hand-edited file may have CRLF line ends
		}
	}
	for i, it := range items {
		text := it.String()
		switch key := strings.TrimRight(text, " "); {
		case strings.TrimSpace(text) == "":
		case count[key] > 0:
			count[key]--
			skipped++
		default:
			idx = append(idx, i)
		}
	}
	return idx, skipped
}

// Texts is the items a queue holds now, as the file has them, without the empty lines. Nothing is locked, so it is a view and not a promise.
func (q Queue) Texts(id state.ID) []string {
	lines, _ := q.lines(id)
	var out []string
	for _, l := range lines {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Merge adds the items that the queue lacks to its end, in the order given, and removes and reorders nothing. Items are compared by text
// with the rule of the JSON (trailing spaces do not count), and by number: when the queue holds "x" once and items holds it twice, one is
// added. It does the comparison and the appends in one hold of the lock, so that nothing added meanwhile is lost or counted twice, and it
// adds what fits under MaxFileBytes and says how many did not. The caller has cleaned and cut the items (MaxItem), and the change is not
// logged here: a bulk change is one entry, which the caller writes.
func (q Queue) Merge(id state.ID, items []textsafe.Text) (MergeResult, error) {
	var r MergeResult
	if err := q.Store.Ensure(); err != nil {
		return r, err
	}
	if !q.hasFolder(id) {
		return r, ErrNoSession
	}
	unlock, err := q.lock()
	if err != nil {
		return r, err
	}
	defer unlock()
	if !q.hasFolder(id) { // looked at again under the lock: a folder that went in between is not made again
		return r, ErrNoSession
	}
	lines, err := q.lines(id)
	if err != nil {
		return r, err
	}
	missing, skipped := Missing(lines, items)
	r.Skipped = skipped
	add := make([]string, len(missing))
	for i, it := range missing {
		add[i] = it.String()
	}
	if len(add) == 0 {
		return r, nil
	}
	if err := q.Store.EnsureSession(id); err != nil {
		return r, err
	}
	f, err := state.OpenRegular(q.file(id), os.O_WRONLY|os.O_APPEND|os.O_CREATE, state.FileMode)
	if err != nil {
		return r, err
	}
	size := int64(0)
	if fi, err := f.Stat(); err == nil {
		size = fi.Size()
		if size > 0 { // a file that does not end in a newline would have the first item glued to its last line
			var last [1]byte
			if rf, err := os.Open(q.file(id)); err == nil {
				if _, err := rf.ReadAt(last[:], size-1); err == nil && last[0] != '\n' {
					if _, err := f.WriteString("\n"); err == nil {
						size++
					}
				}
				rf.Close()
			}
		}
	}
	for i, text := range add {
		if size >= MaxFileBytes { // the same rule as append: the file may pass the limit by its last item, never more
			r.NotAdded = len(add) - i
			break
		}
		if _, err := f.WriteString(text + "\n"); err != nil {
			f.Close()
			return r, err
		}
		size += int64(len(text)) + 1
		r.Added++
	}
	return r, f.Close()
}

// Replace makes the queue hold exactly these items, in this order, and says how many it held and how many it holds. Blank items are left
// out, and items past MaxFileBytes are not written (the count tells). The change is one write of the whole file under the lock. The caller
// has cleaned and cut the items, and the change is not logged here.
func (q Queue) Replace(id state.ID, items []textsafe.Text) (before, after int, err error) {
	if err := q.Store.Ensure(); err != nil {
		return 0, 0, err
	}
	if !q.hasFolder(id) {
		return 0, 0, ErrNoSession
	}
	unlock, err := q.lock()
	if err != nil {
		return 0, 0, err
	}
	defer unlock()
	if !q.hasFolder(id) {
		return 0, 0, ErrNoSession
	}
	before = q.Count(id)
	lines := fit(items)
	if err := q.Store.EnsureSession(id); err != nil {
		return before, 0, err
	}
	if err := q.write(id, lines); err != nil {
		return before, 0, err
	}
	return before, len(lines), nil
}

// fit is the lines of the items that Replace writes, blanks left out: the file may pass MaxFileBytes by its last item and by no more.
func fit(items []textsafe.Text) []string {
	var lines []string
	size := 0
	for _, it := range items {
		text := it.String()
		if strings.TrimSpace(text) == "" {
			continue
		}
		if size >= MaxFileBytes {
			break
		}
		lines = append(lines, text)
		size += len(text) + 1
	}
	return lines
}

// Fits is how many of the items Replace would write. A plan that says how many items a queue will hold uses the same count.
func Fits(items []textsafe.Text) int { return len(fit(items)) }
