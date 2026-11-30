package histlog

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

var t0 = time.Date(2026, 11, 21, 14, 0, 0, 0, time.UTC)

func newLog(t *testing.T) (Log, *time.Time) {
	now := t0
	return Log{Dir: t.TempDir(), Host: "mbp", On: true, MaxMB: 10, Days: 30, Now: func() time.Time { return now }}, &now
}

func txt(s string) textsafe.Text { return textsafe.Clean(s, 200) }

func TestOffWritesNothing(t *testing.T) {
	l, _ := newLog(t)
	l.On = false
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("x")})
	if _, err := os.Stat(filepath.Join(l.Dir, "log")); !os.IsNotExist(err) {
		t.Fatalf("log folder made while off: %v", err)
	}
	if (Log{}).On {
		t.Fatal("zero Log is on")
	}
	Log{Dir: l.Dir, Host: "mbp"}.Record(Entry{Op: QueueAdd, ID: "inbox"})
}

func TestRecordAndRead(t *testing.T) {
	l, now := newLog(t)
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("fix the flaky test")})
	*now = now.Add(time.Minute)
	l.Record(Entry{Op: QueueMove, ID: "inbox", Dest: "c5d0", Text: txt("fix the flaky test")})
	*now = now.Add(time.Minute)
	l.Record(Entry{Op: QueueReorder, ID: "c5d0", Text: txt("a"), From: 3, To: 1})
	l.Record(Entry{Op: QueueEdit, ID: "c5d0", Text: txt("new"), Old: txt("old")})
	got := Read(l.Dir, Query{})
	if len(got) != 4 {
		t.Fatalf("got %d entries", len(got))
	}
	if got[0].Op != QueueAdd || got[1].Dest != "c5d0" || got[2].From != 3 || got[2].To != 1 || got[3].Old.String() != "old" || got[3].Text.String() != "new" {
		t.Fatalf("wrong entries: %+v", got)
	}
	if got := Read(l.Dir, Query{ID: "c5d0"}); len(got) != 3 { // the move counts for its destination
		t.Fatalf("by queue: %d", len(got))
	}
	if got := Read(l.Dir, Query{Op: QueueEdit}); len(got) != 1 {
		t.Fatalf("by op: %d", len(got))
	}
	if got := Read(l.Dir, Query{Limit: 2}); len(got) != 2 || got[1].Op != QueueEdit {
		t.Fatalf("limit: %+v", got)
	}
	if got := Read(l.Dir, Query{Since: t0.Add(90 * time.Second)}); len(got) != 2 {
		t.Fatalf("since: %d", len(got))
	}
}

func TestModes(t *testing.T) {
	l, _ := newLog(t)
	l.Record(Entry{Op: Pin, ID: "c5d0", Text: txt("x")})
	for p, want := range map[string]os.FileMode{l.logDir(): 0o700, l.current(): 0o600} {
		fi, err := os.Stat(p)
		if err != nil || fi.Mode().Perm() != want {
			t.Fatalf("%s: %v %v", p, fi, err)
		}
	}
}

func TestDropsBadAndOversize(t *testing.T) {
	l, _ := newLog(t)
	l.Record(Entry{Op: "nope", ID: "inbox"})
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt(strings.Repeat("\"\\", 100))}) // escapes double: still fits
	if got := Read(l.Dir, Query{}); len(got) != 1 {
		t.Fatalf("got %d", len(got))
	}
	if got := Read(l.Dir, Query{})[0].Text.String(); got != strings.Repeat("\"\\", 100) {
		t.Fatal("text not kept as it was")
	}
}

func TestDoesNotFollowLink(t *testing.T) {
	l, _ := newLog(t)
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Symlink(target, l.current()); err != nil {
		t.Fatal(err)
	}
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("x")})
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("the entry was written through a link")
	}
}

func TestRefusesLinkedFolder(t *testing.T) {
	l, _ := newLog(t)
	other := t.TempDir()
	if err := os.Symlink(other, filepath.Join(l.Dir, "log")); err != nil {
		t.Fatal(err)
	}
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("x")})
	if m, _ := filepath.Glob(filepath.Join(other, "*")); len(m) != 0 {
		t.Fatalf("wrote through a linked folder: %v", m)
	}
}

func TestRollBySize(t *testing.T) {
	l, _ := newLog(t)
	l.MaxMB = 1 // current rolls at 512 KB
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	pad := strings.Repeat("x", 600<<10) // one line is far over maxLine, so write it directly
	if err := os.WriteFile(l.current(), []byte(pad+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("after")})
	if fi, err := os.Stat(l.previous()); err != nil || fi.Size() < 600<<10 {
		t.Fatalf("previous not made: %v", err)
	}
	b, _ := os.ReadFile(l.current())
	if !strings.Contains(string(b), "after") || len(b) > 1000 {
		t.Fatalf("current is not fresh: %d bytes", len(b))
	}
}

func TestRollByAge(t *testing.T) {
	l, now := newLog(t)
	l.Days = 10
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("old")})
	*now = now.Add(4 * 24 * time.Hour) // under 5 days: no roll
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("mid")})
	if _, err := os.Stat(l.previous()); !os.IsNotExist(err) {
		t.Fatal("rolled too early")
	}
	*now = now.Add(2 * 24 * time.Hour)
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("new")})
	if _, err := os.Stat(l.previous()); err != nil {
		t.Fatal("did not roll at half the age")
	}
	b, _ := os.ReadFile(l.current())
	if strings.Count(string(b), "\n") != 1 {
		t.Fatalf("current should hold the new entry only: %q", b)
	}
}

func TestRollSkippedWhenLocked(t *testing.T) {
	l, _ := newLog(t)
	l.MaxMB = 1
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(l.current(), []byte(strings.Repeat("x", 600<<10)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	unlock, ok := state.TryLock(filepath.Join(l.logDir(), "lock"))
	if !ok {
		t.Fatal("no lock")
	}
	defer unlock()
	start := time.Now()
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("x")})
	if time.Since(start) > time.Second {
		t.Fatal("waited for the lock")
	}
	if _, err := os.Stat(l.previous()); !os.IsNotExist(err) {
		t.Fatal("rolled without the lock")
	}
	if !strings.Contains(readAll(t, l.current()), `"op":"queue.add"`) {
		t.Fatal("entry not appended")
	}
}

func readAll(t *testing.T, p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestReaderSkipsBadLinesRepeatsAndOld(t *testing.T) {
	l, now := newLog(t)
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	good := `{"e":"aa","t":"2026-11-21T14:00:00Z","host":"mbp","id":"inbox","op":"queue.add","text":"one"}`
	old := `{"e":"bb","t":"2026-09-01T14:00:00Z","host":"mbp","id":"inbox","op":"queue.add","text":"old"}`
	badID := `{"e":"cc","t":"2026-11-21T14:00:00Z","host":"mbp","id":"../x","op":"queue.add"}`
	badOp := `{"e":"dd","t":"2026-11-21T14:00:00Z","host":"mbp","id":"inbox","op":"rm -rf"}`
	badHost := `{"e":"ee","t":"2026-11-21T14:00:00Z","host":"../evil","id":"inbox","op":"queue.add"}`
	torn := `{"e":"ff","t":"2026-11-21T14:00:0`
	body := strings.Join([]string{old, "garbage", good, good, badID, badOp, badHost, torn}, "\n")
	if err := os.WriteFile(l.current(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got := Read(l.Dir, Query{Days: 30, Now: *now})
	if len(got) != 1 || got[0].E != "aa" {
		t.Fatalf("got %+v", got)
	}
}

func TestReaderCleansText(t *testing.T) {
	l, _ := newLog(t)
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	line := `{"e":"aa","t":"2026-11-21T14:00:00Z","host":"mbp","id":"inbox","op":"queue.add","text":"a\u001b[31mred‮b"}` + "\n"
	if err := os.WriteFile(l.current(), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	got := Read(l.Dir, Query{})
	if len(got) != 1 || got[0].Text.String() != "a[31mredb" {
		t.Fatalf("got %+v", got)
	}
}

func TestReadsHostsMergedAndOneHost(t *testing.T) {
	a, now := newLog(t)
	b := a
	b.Host, b.Now = "desk", func() time.Time { return now.Add(time.Minute) }
	a.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("from mbp")})
	b.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("from desk")})
	if got := Read(a.Dir, Query{}); len(got) != 2 || got[0].Host != "mbp" || got[1].Host != "desk" {
		t.Fatalf("all: %+v", got)
	}
	if got := Read(a.Dir, Query{Host: "desk"}); len(got) != 1 || got[0].Text.String() != "from desk" {
		t.Fatalf("host: %+v", got)
	}
}

func TestClear(t *testing.T) {
	a, _ := newLog(t)
	a.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("x")})
	if err := a.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(a.logDir()); !os.IsNotExist(err) {
		t.Fatal("log folder left")
	}
	if err := a.Clear(); err != nil {
		t.Fatalf("clearing nothing failed: %v", err)
	}
}

func TestHost(t *testing.T) {
	for in, want := range map[string]string{"mbp": "mbp", "mbp.local": "mbp_local", "../x": "_x", "": "host", "inbox": "host", ".": "host", "a b": "a_b"} {
		if got := Host(in); got != want {
			t.Errorf("Host(%q) = %q, want %q", in, got, want)
		}
	}
	if got := Host(strings.Repeat("a", 100)); len(got) != 64 {
		t.Errorf("long host: %d", len(got))
	}
}

func TestReaderSurvivesLongLineAndFuture(t *testing.T) {
	l, now := newLog(t)
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	good := `{"e":"aa","t":"2026-11-21T14:00:00Z","host":"mbp","id":"inbox","op":"queue.add","text":"kept"}`
	future := `{"e":"bb","t":"9999-01-01T00:00:00Z","host":"mbp","id":"inbox","op":"queue.add","text":"forged"}`
	body := strings.Repeat("x", 100<<10) + "\n" + future + "\n" + good + "\n"
	if err := os.WriteFile(l.current(), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got := Read(l.Dir, Query{Now: *now})
	if len(got) != 1 || got[0].E != "aa" {
		t.Fatalf("got %+v", got)
	}
}

func TestDoesNotWriteThroughHardLink(t *testing.T) {
	l, _ := newLog(t)
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(other, []byte("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(other, l.current()); err != nil {
		t.Skip("no hard links here")
	}
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("x")})
	if b, _ := os.ReadFile(other); string(b) != "mine\n" {
		t.Fatalf("wrote through a hard link: %q", b)
	}
}

func TestRollWhenFirstLineIsNoEntry(t *testing.T) {
	l, _ := newLog(t)
	if err := l.ensure(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(l.current(), []byte("junk\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l.Record(Entry{Op: QueueAdd, ID: "inbox", Text: txt("x")})
	if _, err := os.Stat(l.previous()); err != nil {
		t.Fatal("a file with no readable first entry was not rolled")
	}
}

func TestCanonicalKeepsOnlyWhatTheLogWouldWrite(t *testing.T) {
	good := `{"e":"0123456789abcdef","t":"2026-11-30T18:00:00Z","host":"mbp","id":"abc123","op":"queue.add","text":"fix the test"}`
	cases := map[string]string{
		"not json":        "this is not json",
		"an unknown op":   `{"e":"1","t":"2026-11-30T18:00:00Z","host":"mbp","id":"abc123","op":"rm -rf"}`,
		"a bad id":        `{"e":"2","t":"2026-11-30T18:00:00Z","host":"mbp","id":"../x","op":"queue.add"}`,
		"a bad host":      `{"e":"3","t":"2026-11-30T18:00:00Z","host":"a b","id":"abc123","op":"queue.add"}`,
		"a bad time":      `{"e":"4","t":"yesterday","host":"mbp","id":"abc123","op":"queue.add"}`,
		"no entry id":     `{"t":"2026-11-30T18:00:00Z","host":"mbp","id":"abc123","op":"queue.add"}`,
		"a line too long": `{"e":"5","t":"2026-11-30T18:00:00Z","host":"mbp","id":"abc123","op":"queue.add","text":"` + strings.Repeat("x", 5000) + `"}`,
		"a repeat":        good,
	}
	var in strings.Builder
	in.WriteString(good + "\n\n")
	for _, l := range cases {
		in.WriteString(l + "\n")
	}
	in.WriteString(`{"e":"6","t":"2026-11-30T18:00:01Z","host":"mbp","id":"abc123","op":"queue.add","text":"red\u001b[31m ‮bidi","extra":"unknown field","old":"` + strings.Repeat("y", 300) + `"}` + "\n")
	out, kept, dropped := Canonical([]byte(in.String()))
	if kept != 2 || dropped != len(cases) {
		t.Fatalf("kept %d, dropped %d, want 2 and %d\n%s", kept, dropped, len(cases), out)
	}
	if bytes.ContainsAny(out, "\x1b‮") || strings.Contains(string(out), "unknown field") || strings.Contains(string(out), "extra") {
		t.Errorf("what is not the log's own got through: %q", out)
	}
	// what it writes is what the reader reads, entry for entry
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "log"), 0o700)
	os.WriteFile(filepath.Join(dir, "log", "current.jsonl"), out, 0o600)
	items := Read(dir, Query{})
	if len(items) != 2 || items[0].E != "0123456789abcdef" || items[1].Text.String() != "red[31m bidi" || len([]rune(items[1].Old.String())) != 200 {
		t.Errorf("%+v", items)
	}
	if again, k, d := Canonical(out); !bytes.Equal(again, out) || k != 2 || d != 0 {
		t.Errorf("canonical form is stable: %d, %d", k, d)
	}
}

func TestReplaceWritesTheTwoFilesAndRemovesWhatIsNil(t *testing.T) {
	dir := t.TempDir()
	l := Log{Dir: dir, Host: "mbp", On: true}
	l.Record(Entry{Op: QueueAdd, ID: "abc123", Text: textsafe.Clean("old", 200)})
	if err := l.Replace([]byte("{\"new\":1}\n"), nil); err != nil {
		t.Fatal(err)
	}
	cur, err := os.ReadFile(filepath.Join(dir, "log", "current.jsonl"))
	if err != nil || string(cur) != "{\"new\":1}\n" {
		t.Errorf("%q, %v", cur, err)
	}
	if fi, _ := os.Stat(filepath.Join(dir, "log", "current.jsonl")); fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode())
	}
	if _, err := os.Stat(filepath.Join(dir, "log", "previous.jsonl")); !os.IsNotExist(err) {
		t.Errorf("a nil file is removed: %v", err)
	}
	ents, _ := os.ReadDir(filepath.Join(dir, "log"))
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".replace-") {
			t.Errorf("a temporary file stayed: %s", e.Name())
		}
	}
}

func TestRestoreIsAKnownOp(t *testing.T) {
	dir := t.TempDir()
	Log{Dir: dir, Host: "mbp", On: true}.Record(Entry{Op: Restore, ID: state.Inbox, Text: textsafe.Clean("merge: 3 items in 1 queues, 0 names", 200)})
	items := Read(dir, Query{Op: Restore})
	if len(items) != 1 || !KnownOp("restore") {
		t.Errorf("%+v", items)
	}
}

func TestCanonicalAllKeepsAnEntryThatBothFilesHaveOnce(t *testing.T) {
	a := `{"e":"aaaa","t":"2026-11-30T18:00:00Z","host":"mbp","id":"abc123","op":"queue.add","text":"one"}` + "\n"
	b := `{"e":"bbbb","t":"2026-11-30T18:00:01Z","host":"mbp","id":"abc123","op":"queue.add","text":"two"}` + "\n"
	outs, kept, dropped := CanonicalAll([]byte(a), []byte(a+b))
	if kept != 2 || dropped != 1 || strings.Contains(string(outs[1]), "aaaa") || !strings.Contains(string(outs[1]), "bbbb") {
		t.Errorf("%d %d %q", kept, dropped, outs)
	}
	bom := append([]byte("\xef\xbb\xbf"), a...)
	if _, kept, _ := Canonical(bom); kept != 1 {
		t.Errorf("a byte order mark on the first line: %d", kept)
	}
}

func TestReplaceLeavesTheLogAsItWasWhenAFileCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	l := Log{Dir: dir, Host: "mbp", On: true}
	l.Record(Entry{Op: QueueAdd, ID: "abc123", Text: textsafe.Clean("old", 200)})
	before, _ := os.ReadFile(filepath.Join(dir, "log", "current.jsonl"))
	os.Chmod(filepath.Join(dir, "log"), 0o500) // no new file can be made in it
	defer os.Chmod(filepath.Join(dir, "log"), 0o700)
	if os.Getuid() == 0 {
		t.Skip("root writes anywhere")
	}
	if err := l.Replace([]byte("new\n"), []byte("newer\n")); err == nil {
		t.Fatal("a replace in a folder that cannot be written succeeded")
	}
	after, _ := os.ReadFile(filepath.Join(dir, "log", "current.jsonl"))
	if !bytes.Equal(before, after) {
		t.Errorf("the log changed: %q", after)
	}
}

func TestClearRemovesWhatACutShortReplaceLeft(t *testing.T) {
	dir := t.TempDir()
	l := Log{Dir: dir, Host: "mbp", On: true}
	l.Record(Entry{Op: QueueAdd, ID: "abc123", Text: textsafe.Clean("x", 200)})
	os.WriteFile(filepath.Join(dir, "log", ".replace-123456"), []byte("left"), 0o600)
	if err := l.Clear(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "log")); !os.IsNotExist(err) {
		t.Errorf("the log folder stayed: %v", err)
	}
}
