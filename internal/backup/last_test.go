package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/state"
)

func TestTheRecordOfTheLastBackupRoundTrips(t *testing.T) {
	st := newStore(t)
	if _, ok := ReadLast(st); ok {
		t.Fatal("a record where there is none")
	}
	if err := RecordLast(st, at, "sitrep-mbp-20261130T180000Z-ab12.tar.gz"); err != nil {
		t.Fatal(err)
	}
	l, ok := ReadLast(st)
	if !ok || !l.At.Equal(at) || l.Name.String() != "sitrep-mbp-20261130T180000Z-ab12.tar.gz" {
		t.Errorf("%+v, %v", l, ok)
	}
	if fi, err := os.Stat(filepath.Join(st.Dir, LastFile)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("%v, %v", fi, err)
	}
}

func TestABrokenOrHostileRecordIsNoRecord(t *testing.T) {
	target := filepath.Join(t.TempDir(), "elsewhere")
	os.WriteFile(target, []byte("1764525600 other.tar.gz\n"), 0o600)
	for name, body := range map[string]string{"empty": "", "text": "yesterday x\n", "negative": "-5 x\n", "zero": "0 x\n", "huge": "99999999999999999999 x\n", "far future": "9999999999999 x\n"} {
		st := newStore(t)
		os.WriteFile(filepath.Join(st.Dir, LastFile), []byte(body), 0o600)
		if _, ok := ReadLast(st); ok {
			t.Errorf("%s: read as a record", name)
		}
	}
	st := newStore(t)
	if err := os.Symlink(target, filepath.Join(st.Dir, LastFile)); err != nil {
		t.Fatal(err)
	}
	if _, ok := ReadLast(st); ok {
		t.Error("a link was followed")
	}
	st2 := newStore(t)
	os.WriteFile(filepath.Join(st2.Dir, LastFile), []byte("1764525600 evil\x1b[31m‮ name\n"), 0o600)
	if l, ok := ReadLast(st2); !ok || strings.ContainsAny(l.Name.String(), "\x1b‮") {
		t.Errorf("%+v, %v", l, ok)
	}
}

func TestNoticeOnlyForSomeoneWhoBacksUpAndOnlyWhenItIsOld(t *testing.T) {
	st := newStore(t)
	if n := Notice(st, 2, at); n != "" {
		t.Errorf("nobody who has never backed up is nagged: %q", n)
	}
	RecordLast(st, at.Add(-47*time.Hour), "a.tar.gz")
	if n := Notice(st, 2, at); n != "" {
		t.Errorf("47 hours is not more than 2 days: %q", n)
	}
	RecordLast(st, at.Add(-3*24*time.Hour-time.Hour), "a.tar.gz")
	if n := Notice(st, 2, at); n != "Backup: the last one was 3 days ago (sitrep backup)" {
		t.Errorf("%q", n)
	}
	if n := Notice(st, 0, at); n != "" {
		t.Errorf("0 turns it off: %q", n)
	}
	RecordLast(st, at.Add(-49*time.Hour), "a.tar.gz")
	if n := Notice(st, 2, at); n != "Backup: the last one was 2 days ago (sitrep backup)" {
		t.Errorf("%q", n)
	}
	RecordLast(st, at.Add(48*time.Hour), "a.tar.gz") // the clock moved back: the backup is from the future, which is recent
	if n := Notice(st, 2, at); n != "" {
		t.Errorf("%q", n)
	}
}

var _ = state.Inbox
