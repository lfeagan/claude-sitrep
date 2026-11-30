package backup

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func listing(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

func TestFileName(t *testing.T) {
	re := regexp.MustCompile(`^sitrep-my_host-20261130T180000Z-[0-9a-f]{4}\.tar\.gz$`)
	if n := FileName("my_host", at); !re.MatchString(n) {
		t.Errorf("name %q", n)
	}
}

func TestWriteFileMakesTheArchiveOwnerOnlyAndLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	w, err := WriteFile(dir, "a.tar.gz", time.Second, func(w io.Writer) error { _, err := w.Write([]byte("data")); return err })
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(w.Path); err != nil || fi.Mode().Perm() != 0o600 || fi.Size() != 4 || w.Size != 4 || !w.ModeKept {
		t.Errorf("%+v, %v, %v", w, fi, err)
	}
	if got := listing(t, dir); len(got) != 1 || got[0] != "a.tar.gz" {
		t.Errorf("folder holds %v", got)
	}
}

func TestWriteFileNeverMakesTheFolderAndRefusesAFile(t *testing.T) {
	base := t.TempDir()
	gone := filepath.Join(base, "nas")
	if _, err := WriteFile(gone, "a", time.Second, func(io.Writer) error { return nil }); err == nil {
		t.Error("a folder that does not exist, as an unmounted share does not")
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Errorf("the folder was made: %v", err)
	}
	file := filepath.Join(base, "file")
	os.WriteFile(file, nil, 0o600)
	if _, err := WriteFile(file, "a", time.Second, func(io.Writer) error { return nil }); err == nil {
		t.Error("a file is no folder")
	}
}

func TestWriteFileFollowsALinkToTheFolderOnce(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "share")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	w, err := WriteFile(link, "a.tar.gz", time.Second, func(w io.Writer) error { _, err := w.Write([]byte("x")); return err })
	resolved, _ := filepath.EvalSymlinks(real)
	if err != nil || filepath.Dir(w.Path) != resolved {
		t.Errorf("%+v, %v, want the folder %s", w, err, resolved)
	}
	if got := listing(t, real); len(got) != 1 {
		t.Errorf("folder holds %v", got)
	}
}

func TestWriteFileKeepsWhatIsThereAndCleansUpAfterAFailure(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.tar.gz"), []byte("keep"), 0o600)
	if _, err := WriteFile(dir, "a.tar.gz", time.Second, func(w io.Writer) error { return nil }); err == nil {
		t.Error("an existing name was replaced")
	}
	boom := errors.New("boom")
	if _, err := WriteFile(dir, "b.tar.gz", time.Second, func(io.Writer) error { return boom }); !errors.Is(err, boom) {
		t.Errorf("%v", err)
	}
	if got := listing(t, dir); len(got) != 1 || got[0] != "a.tar.gz" {
		t.Errorf("folder holds %v: no temporary file, and the old archive as it was", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.tar.gz")); string(b) != "keep" {
		t.Errorf("the old archive was changed: %q", b)
	}
}

func TestWriteFileGivesUpOnAStalledWrite(t *testing.T) {
	dir := t.TempDir()
	release := make(chan struct{})
	defer close(release)
	start := time.Now()
	_, err := WriteFile(dir, "a.tar.gz", 100*time.Millisecond, func(io.Writer) error { <-release; return nil })
	if !errors.Is(err, ErrTimeout) || time.Since(start) > 2*time.Second {
		t.Fatalf("%v after %v", err, time.Since(start))
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(listing(t, dir)) > 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if got := listing(t, dir); len(got) != 0 {
		t.Errorf("the temporary file stayed: %v", got)
	}
}

func TestAnArchiveThatFinishesAfterTheTimeoutIsNotPublished(t *testing.T) {
	dir := t.TempDir()
	release := make(chan struct{})
	_, err := WriteFile(dir, "late.tar.gz", 50*time.Millisecond, func(w io.Writer) error {
		<-release
		_, err := w.Write([]byte("late"))
		return err
	})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("%v", err)
	}
	close(release)
	time.Sleep(300 * time.Millisecond)
	for _, n := range listing(t, dir) {
		if n == "late.tar.gz" {
			t.Errorf("the caller was told it failed, and the archive appeared anyway")
		}
	}
}

func TestPublishNeverReplacesAFile(t *testing.T) {
	dir := t.TempDir()
	tmp, final := filepath.Join(dir, "tmp"), filepath.Join(dir, "final")
	os.WriteFile(tmp, []byte("new"), 0o600)
	os.WriteFile(final, []byte("old"), 0o600)
	if err := publish(tmp, final); !errors.Is(err, os.ErrExist) {
		t.Errorf("%v", err)
	}
	if b, _ := os.ReadFile(final); string(b) != "old" {
		t.Errorf("replaced: %q", b)
	}
	os.Remove(final)
	if err := publish(tmp, final); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(final); string(b) != "new" {
		t.Errorf("%q", b)
	}
	if _, err := os.Lstat(tmp); !os.IsNotExist(err) {
		t.Errorf("the temporary name is still there: %v", err)
	}
}

func TestWriteFileSaysWhyAFolderCannotBeUsed(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can use any folder")
	}
	base := t.TempDir()
	locked := filepath.Join(base, "locked")
	os.Mkdir(locked, 0o700)
	inner := filepath.Join(locked, "inner")
	os.Mkdir(inner, 0o700)
	os.Chmod(locked, 0)
	defer os.Chmod(locked, 0o700)
	_, err := WriteFile(inner, "a", time.Second, func(io.Writer) error { return nil })
	if err == nil || strings.Contains(err.Error(), "never made") {
		t.Errorf("a permission error is not 'does not exist': %v", err)
	}
}
