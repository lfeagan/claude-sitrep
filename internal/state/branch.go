package state

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A Branch is a session that `sitrep branch` forked from another, its parent (docs/BRANCH.md). The fork's transcript does not name the
// parent, so `sitrep branch` writes a pending record under the Branch's new id before it starts Claude, and the SessionStart hook of the
// fork takes it and writes the file parent in the Branch's folder.

// BranchesDir holds the pending records, one file per Branch that has not started yet, named by its id.
func (s Store) BranchesDir() string { return filepath.Join(s.Dir, "branches") }

// branchesOK says the folder of pending records is a folder and not a link, so that nothing is read or removed through one.
func (s Store) branchesOK() bool {
	fi, err := os.Lstat(s.BranchesDir())
	return err == nil && fi.IsDir()
}

// MaxTopic is the longest topic of a Branch, in characters.
const MaxTopic = 80

// Parent is the session a Branch was forked from, or "" when the session is no Branch. Only a regular file that is not a link, holds at most
// 128 bytes and has a session id on its first line counts.
func (s Store) Parent(id ID) ID { return s.idFile(id, "parent") }

// idFile reads a file of a session that names another session: a regular file that is not a link, at most 128 bytes, with a session id that is
// not id itself on its first line.
func (s Store) idFile(id ID, name string) ID {
	if id == Inbox {
		return ""
	}
	path := s.Path(id, name)
	if fi, err := os.Lstat(path); err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	b, err := ReadFile(path, 129)
	if err != nil || len(b) > 128 {
		return ""
	}
	if p, _, _ := strings.Cut(string(b), "\n"); SessionID(p) && ID(p) != id {
		return ID(p)
	}
	return ""
}

// Continued is the session that a session's conversation went on as after a /clear, which `sitrep adopt` recorded (docs/ADOPT-LINK.md), or ""
// when there is no such record. It is read as Parent is.
func (s Store) Continued(id ID) ID { return s.idFile(id, "continued") }

// SetContinued records that the conversation of from went on as to.
func (s Store) SetContinued(from, to ID) error {
	return s.WriteFile(s.Path(from, "continued"), []byte(string(to)+"\n"))
}

// SetParent records the parent of a Branch.
func (s Store) SetParent(id, parent ID) error {
	return s.WriteFile(s.Path(id, "parent"), []byte(string(parent)+"\n"))
}

// WriteBranch writes the pending record of a Branch that is about to start: the parent's id, and the topic on the second line. The topic is
// cleaned by the caller and cleaned again by the hook.
func (s Store) WriteBranch(branch, parent ID, topic string) error {
	if !SessionID(string(branch)) || !SessionID(string(parent)) || strings.ContainsAny(topic, "\n\r") {
		return os.ErrInvalid
	}
	return s.WriteFile(filepath.Join(s.BranchesDir(), string(branch)), []byte(string(parent)+"\n"+topic+"\n"))
}

// TakeBranch reads and removes the pending record of a Branch, and says whether there was one that names a session. A record that is no
// regular file is neither read nor removed.
func (s Store) TakeBranch(branch ID) (parent ID, topic string, ok bool) {
	if !SessionID(string(branch)) || !s.branchesOK() {
		return "", "", false
	}
	path := filepath.Join(s.BranchesDir(), string(branch))
	b, err := ReadFile(path, 1024)
	if err != nil {
		return "", "", false
	}
	_ = os.Remove(path)
	p, rest, _ := strings.Cut(string(b), "\n")
	topic, _, _ = strings.Cut(rest, "\n")
	if !SessionID(p) || ID(p) == branch {
		return "", "", false
	}
	return ID(p), topic, true
}

// PruneBranches removes the pending records older than age: a Branch whose Claude never started leaves one. Each is removed by its own path,
// and only a regular file with an id for a name.
func (s Store) PruneBranches(now time.Time, age time.Duration) {
	if !s.branchesOK() {
		return
	}
	entries, _ := os.ReadDir(s.BranchesDir())
	for _, e := range entries {
		if !e.Type().IsRegular() || !SessionID(e.Name()) {
			continue
		}
		if fi, err := e.Info(); err == nil && now.Sub(fi.ModTime()) > age {
			_ = os.Remove(filepath.Join(s.BranchesDir(), e.Name()))
		}
	}
}
