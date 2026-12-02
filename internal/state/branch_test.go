package state

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestParentReadsOnlyAValidRecord(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if s.Parent("kid") != "" {
		t.Fatal("no file is no parent")
	}
	if err := s.SetParent("kid", "mom"); err != nil || s.Parent("kid") != "mom" {
		t.Fatalf("SetParent: %v, Parent %q", err, s.Parent("kid"))
	}
	if fi, _ := os.Stat(s.Path("kid", "parent")); fi.Mode().Perm() != FileMode {
		t.Errorf("mode %v", fi.Mode())
	}
	path := s.Path("kid", "parent")
	for name, body := range map[string]string{"bad id": "../x\n", "inbox": "inbox\n", "itself": "kid\n", "empty": "", "huge": strings.Repeat("a", 200) + "\n"} {
		os.WriteFile(path, []byte(body), 0o600)
		if got := s.Parent("kid"); got != "" {
			t.Errorf("%s: parent %q", name, got)
		}
	}
	os.Remove(path)
	other := filepath.Join(t.TempDir(), "p")
	os.WriteFile(other, []byte("mom\n"), 0o600)
	os.Symlink(other, path)
	if s.Parent("kid") != "" {
		t.Error("a link is no parent")
	}
	os.Remove(path)
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if s.Parent("kid") != "" { // and it returns: a pipe never blocks the read
		t.Error("a pipe is no parent")
	}
	if s.Parent(Inbox) != "" {
		t.Error("the inbox is no Branch")
	}
}

func TestABranchRecordIsTakenOnce(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if err := s.WriteBranch("kid", "mom", "why is x slow"); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(s.BranchesDir())
	if err != nil || fi.Mode().Perm() != DirMode {
		t.Fatalf("branches folder: %v %v", err, fi)
	}
	parent, topic, ok := s.TakeBranch("kid")
	if !ok || parent != "mom" || topic != "why is x slow" {
		t.Fatalf("TakeBranch = %q %q %v", parent, topic, ok)
	}
	if _, _, ok := s.TakeBranch("kid"); ok {
		t.Error("a record is taken once")
	}
	for _, c := range []struct{ branch, parent ID }{{"../x", "mom"}, {"kid", "inbox"}, {"inbox", "mom"}} {
		if s.WriteBranch(c.branch, c.parent, "") == nil {
			t.Errorf("WriteBranch(%q, %q) was accepted", c.branch, c.parent)
		}
	}
	if s.WriteBranch("kid", "mom", "two\nlines") == nil {
		t.Error("a topic of two lines was accepted")
	}
}

func TestTakeBranchRefusesAHostileRecord(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	os.MkdirAll(s.BranchesDir(), 0o700)
	path := filepath.Join(s.BranchesDir(), "kid")
	for name, body := range map[string]string{"bad parent": "../x\nt\n", "itself": "kid\n", "inbox": "inbox\n", "empty": ""} {
		os.WriteFile(path, []byte(body), 0o600)
		if _, _, ok := s.TakeBranch("kid"); ok {
			t.Errorf("%s was taken", name)
		}
		if _, err := os.Lstat(path); err == nil {
			t.Errorf("%s: the record stayed", name)
		}
	}
	other := filepath.Join(t.TempDir(), "r")
	os.WriteFile(other, []byte("mom\n"), 0o600)
	os.Symlink(other, path)
	if _, _, ok := s.TakeBranch("kid"); ok {
		t.Error("a link was taken")
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("the file behind a link was touched")
	}
	if _, _, ok := s.TakeBranch("../kid"); ok {
		t.Error("a path was taken")
	}
}

func TestPruneBranchesRemovesOnlyOldRecords(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	now := time.Now()
	s.WriteBranch("old", "mom", "")
	s.WriteBranch("new", "mom", "")
	past := now.Add(-48 * time.Hour)
	os.Chtimes(filepath.Join(s.BranchesDir(), "old"), past, past)
	os.Mkdir(filepath.Join(s.BranchesDir(), "dir"), 0o700)
	os.Chtimes(filepath.Join(s.BranchesDir(), "dir"), past, past)
	s.PruneBranches(now, 24*time.Hour)
	if _, err := os.Stat(filepath.Join(s.BranchesDir(), "old")); err == nil {
		t.Error("an old record stayed")
	}
	for _, n := range []string{"new", "dir"} {
		if _, err := os.Stat(filepath.Join(s.BranchesDir(), n)); err != nil {
			t.Errorf("%s was removed", n)
		}
	}
	(Store{Dir: filepath.Join(t.TempDir(), "none")}).PruneBranches(now, time.Hour) // no folder: nothing to do
}

func TestBranchesFolderThatIsALinkIsNotWrittenThrough(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	elsewhere := t.TempDir()
	os.Symlink(elsewhere, s.BranchesDir())
	if s.WriteBranch("kid", "mom", "") == nil {
		t.Error("written through a link")
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Errorf("wrote %v", entries)
	}
}

func TestNothingIsReadOrRemovedThroughALinkedBranchesFolder(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	elsewhere := t.TempDir()
	victim := filepath.Join(elsewhere, "Makefile")
	record := filepath.Join(elsewhere, "kid")
	os.WriteFile(victim, []byte("all:\n"), 0o600)
	os.WriteFile(record, []byte("mom\n"), 0o600)
	past := time.Now().Add(-48 * time.Hour)
	os.Chtimes(victim, past, past)
	os.Symlink(elsewhere, s.BranchesDir())
	s.PruneBranches(time.Now(), time.Hour)
	if _, _, ok := s.TakeBranch("kid"); ok {
		t.Error("a record was taken through a link")
	}
	for _, p := range []string{victim, record} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s was removed through a link", filepath.Base(p))
		}
	}
}

func TestContinuedReadsOnlyAValidRecord(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	if err := s.SetContinued("old", "new"); err != nil || s.Continued("old") != "new" {
		t.Fatalf("%v %q", err, s.Continued("old"))
	}
	path := s.Path("old", "continued")
	for name, body := range map[string]string{"bad id": "../x\n", "itself": "old\n", "huge": strings.Repeat("a", 200)} {
		os.WriteFile(path, []byte(body), 0o600)
		if got := s.Continued("old"); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
	os.Remove(path)
	os.Symlink("/etc/hosts", path)
	if s.Continued("old") != "" {
		t.Error("a link is no record")
	}
}
