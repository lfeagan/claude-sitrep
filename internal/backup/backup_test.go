package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

var at = time.Date(2026, 11, 30, 18, 0, 0, 0, time.UTC)

func newStore(t *testing.T) state.Store {
	t.Helper()
	st := state.Open(t.TempDir())
	if err := st.Ensure(); err != nil {
		t.Fatal(err)
	}
	return st
}

func put(t *testing.T, st state.Store, id state.ID, name, body string) {
	t.Helper()
	if err := st.EnsureSession(id); err != nil {
		t.Fatal(err)
	}
	if err := st.WriteFile(st.Path(id, name), []byte(body)); err != nil {
		t.Fatal(err)
	}
}

func names(files []File) []string {
	var out []string
	for _, f := range files {
		out = append(out, f.Name)
	}
	sort.Strings(out)
	return out
}

func TestCollectSavesTheFixedNamesOnly(t *testing.T) {
	st := newStore(t)
	if err := st.WriteFile(filepath.Join(st.Dir, "inbox.queue"), []byte("one\ntwo\n")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"notes", "queue", "alias", "cwd", "pinned", "state", "count", "stamp", "context", "nudge", "snooze", "blocked"} {
		put(t, st, "abc123", name, "x\n")
	}
	put(t, st, "orphan1", "queue", "no notes yet\n") // a queue can be added to a session that no hook has seen: its items are saved
	os.WriteFile(filepath.Join(st.Dir, "sitrep.conf"), []byte("SITREP_THEME=pastel\n"), 0o600)
	os.WriteFile(filepath.Join(st.Dir, "sitrep.conf.bak.20261121"), []byte("old"), 0o600)
	os.WriteFile(filepath.Join(st.Dir, "update"), []byte("1 1.0.0\n"), 0o600)
	files, stats, err := Collect(st, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"inbox.queue", "sessions/abc123/alias", "sessions/abc123/cwd", "sessions/abc123/notes", "sessions/abc123/pinned", "sessions/abc123/queue", "sessions/orphan1/queue", "sitrep.conf"}
	if got := names(files); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("saved %v, want %v", got, want)
	}
	if stats.Sessions != 2 || stats.InboxItems != 2 || stats.QueueItems != 2 || stats.Files != len(want) {
		t.Errorf("stats %+v", stats)
	}
}

func TestCollectSavesTheLogUnlessAskedNot(t *testing.T) {
	st := newStore(t)
	put(t, st, "abc123", "notes", "Objective: x\n")
	if files, _, err := Collect(st, true); err != nil || len(files) != 1 {
		t.Fatalf("no log folder is no error: %v, %v", names(files), err)
	}
	os.MkdirAll(filepath.Join(st.Dir, "log"), 0o700)
	os.WriteFile(filepath.Join(st.Dir, "log", "current.jsonl"), []byte("{}\n"), 0o600)
	os.WriteFile(filepath.Join(st.Dir, "log", "previous.jsonl"), []byte("{}\n"), 0o600)
	files, _, err := Collect(st, true)
	if err != nil || strings.Join(names(files), " ") != "log/current.jsonl log/previous.jsonl sessions/abc123/notes" {
		t.Errorf("with the log: %v, %v", names(files), err)
	}
	if files, _, _ := Collect(st, false); strings.Join(names(files), " ") != "sessions/abc123/notes" {
		t.Errorf("--no-log: %v", names(files))
	}
}

func TestCollectSaysWhatItCouldNotSave(t *testing.T) {
	st := newStore(t)
	put(t, st, "abc123", "notes", "Objective: x\n")
	target := filepath.Join(t.TempDir(), "secret")
	os.WriteFile(target, []byte("not yours\n"), 0o600)
	if err := os.Symlink(target, st.Path("abc123", "queue")); err != nil {
		t.Fatal(err)
	}
	long := state.ID(strings.Repeat("a", 120))
	put(t, st, long, "notes", "Objective: long id\n")
	files, stats, err := Collect(st, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.Contains(string(f.Data), "not yours") {
			t.Errorf("read through a link: %s", f.Name)
		}
	}
	if len(stats.Skipped) != 2 {
		t.Errorf("skipped %v: the linked queue, and the session whose names are too long", stats.Skipped)
	}
}

func TestCollectRefusesTheOldLayoutAndAMissingFolder(t *testing.T) {
	st := newStore(t)
	os.WriteFile(filepath.Join(st.Dir, "abcd1234.txt"), []byte("Objective: old\n"), 0o600)
	if _, _, err := Collect(st, true); err != ErrOldLayout {
		t.Errorf("old layout: %v", err)
	}
	if _, _, err := Collect(state.Open(filepath.Join(t.TempDir(), "nowhere")), true); err != ErrNoState {
		t.Errorf("no folder: %v", err)
	}
}

// read opens an archive the way a restore will have to: the manifest first, regular files only.
func read(t *testing.T, data []byte) (Manifest, map[string][]byte, []string) {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	got := map[string][]byte{}
	var order []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg || h.Mode != 0o600 {
			t.Errorf("%s: type %v, mode %o", h.Name, h.Typeflag, h.Mode)
		}
		b, _ := io.ReadAll(tr)
		got[h.Name] = b
		order = append(order, h.Name)
	}
	var m Manifest
	if err := json.Unmarshal(got["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	return m, got, order
}

func TestTheArchiveHasTheManifestFirstAndMatchingChecksums(t *testing.T) {
	st := newStore(t)
	put(t, st, "abc123", "notes", "Objective: x\n")
	put(t, st, "abc123", "queue", "a\nb\n")
	files, _, err := Collect(st, true)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManifest(files, "1.2.3", "myhost", at)
	data, err := Bytes(m, files, at)
	if err != nil {
		t.Fatal(err)
	}
	got, entries, order := read(t, data)
	if order[0] != "manifest.json" || got.Version != FormatVersion || got.Sitrep != "1.2.3" || got.Host != "myhost" || got.Time != "2026-11-30T18:00:00Z" {
		t.Errorf("manifest %+v, order %v", got, order)
	}
	if len(got.Files) != len(files) || len(order) != len(files)+1 {
		t.Fatalf("%d manifest entries, %d files, %d archive entries", len(got.Files), len(files), len(order))
	}
	for _, e := range got.Files {
		sum := sha256.Sum256(entries[e.Name])
		if e.SHA256 != hex.EncodeToString(sum[:]) || e.Size != int64(len(entries[e.Name])) {
			t.Errorf("%s: %+v", e.Name, e)
		}
	}
}

// A move between two queues is one change under the lock, so a copy that holds the item twice, or not at all, has read the queues at two
// moments.
func TestACopyTakenDuringMovesHoldsTheItemOnce(t *testing.T) {
	st := newStore(t)
	for _, id := range []state.ID{"aaa111", "bbb222"} {
		put(t, st, id, "notes", "Objective: x\n")
	}
	q := queue.Queue{Store: st}
	if _, err := q.Add("aaa111", textsafe.Clean("the item", 0)); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		from, to := state.ID("aaa111"), state.ID("bbb222")
		for {
			select {
			case <-stop:
				return
			default:
			}
			if _, err := q.Move(from, to, 1, nil); err == nil {
				from, to = to, from
			}
		}
	}()
	for i := 0; i < 300; i++ {
		files, _, err := Collect(st, false)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range files {
			if strings.HasSuffix(f.Name, "/queue") {
				n += strings.Count(string(f.Data), "the item\n")
			}
		}
		if n != 1 {
			close(stop)
			<-done
			t.Fatalf("round %d: the copy holds the item %d times", i, n)
		}
	}
	close(stop)
	<-done
}

func TestTheLockIsFreeOnceCollectReturns(t *testing.T) {
	st := newStore(t)
	put(t, st, "abc123", "notes", "Objective: x\n")
	if _, _, err := Collect(st, true); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() {
		_, err := queue.Queue{Store: st}.Add("abc123", textsafe.Clean("after", 0))
		finished <- err
	}()
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("an add waits for a backup that has read its files")
	}
}

func TestTheLongestIdThatARestoreAcceptsIsSavedAndOneMoreIsNot(t *testing.T) {
	st := newStore(t)
	fits := state.ID(strings.Repeat("a", MaxName-len("sessions//pinned")))
	tooLong := state.ID(strings.Repeat("b", len(fits)+1))
	for _, id := range []state.ID{fits, tooLong} {
		put(t, st, id, "notes", "Objective: x\n")
		put(t, st, id, "pinned", "")
		put(t, st, id, "queue", "item\n")
	}
	files, stats, err := Collect(st, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Skipped) != 1 || !strings.Contains(stats.Skipped[0], string(tooLong)) {
		t.Errorf("skipped %v", stats.Skipped)
	}
	data, err := Bytes(NewManifest(files, "1", "h", at), files, at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(bytes.NewReader(data)); err != nil {
		t.Errorf("an archive that Collect makes is one that Read accepts: %v", err)
	}
}

func TestIdsThatDifferOnlyInCaseAreSavedOnce(t *testing.T) {
	st := newStore(t)
	put(t, st, "AbC123", "notes", "Objective: x\n")
	if _, err := os.Lstat(st.SessionDir("abc123")); err == nil {
		t.Skip("this file system ignores case")
	}
	put(t, st, "abc123", "notes", "Objective: y\n")
	files, stats, err := Collect(st, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Skipped) != 1 || !strings.Contains(stats.Skipped[0], "only in case") {
		t.Errorf("skipped %v", stats.Skipped)
	}
	data, _ := Bytes(NewManifest(files, "1", "h", at), files, at)
	if _, err := Read(bytes.NewReader(data)); err != nil {
		t.Errorf("a restore refuses two ids that differ only in case, so the backup must not make that: %v", err)
	}
}

func TestAQueueFileThatPassedItsLimitByItsLastItemIsSaved(t *testing.T) {
	st := newStore(t)
	put(t, st, "abc123", "notes", "Objective: x\n")
	put(t, st, "abc123", "queue", strings.Repeat("y", queue.MaxFileBytes+300)+"\n") // the file may pass the limit by one item
	files, stats, err := Collect(st, false)
	if err != nil || len(stats.Skipped) != 0 {
		t.Fatalf("%v %v", err, stats.Skipped)
	}
	data, _ := Bytes(NewManifest(files, "1", "h", at), files, at)
	if _, err := Read(bytes.NewReader(data)); err != nil {
		t.Errorf("a restore reads what a backup of such a queue holds: %v", err)
	}
}

func TestTheStatsSayWhetherTheLogAndTheConfAreIn(t *testing.T) {
	st := newStore(t)
	put(t, st, "abc123", "notes", "Objective: x\n")
	if _, s, _ := Collect(st, true); s.HasLog || s.HasConf {
		t.Errorf("%+v", s)
	}
	os.MkdirAll(filepath.Join(st.Dir, "log"), 0o700)
	os.WriteFile(filepath.Join(st.Dir, "log", "current.jsonl"), []byte("{}\n"), 0o600)
	os.WriteFile(filepath.Join(st.Dir, "sitrep.conf"), []byte("SITREP_THEME=nord\n"), 0o600)
	if _, s, _ := Collect(st, true); !s.HasLog || !s.HasConf {
		t.Errorf("%+v", s)
	}
	if _, s, _ := Collect(st, false); s.HasLog || !s.HasConf {
		t.Errorf("--no-log: %+v", s)
	}
}
