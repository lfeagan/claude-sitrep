package backup

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// ErrTimeout says the archive was not written in time. A stalled network mount cannot be interrupted from inside a program, so the
// temporary file may be left behind: its name begins with TempPrefix.
var ErrTimeout = errors.New("the destination did not finish in time (is the share still mounted?)")

// TempPrefix begins the name of an archive that is being written. A finished archive never has it.
const TempPrefix = ".sitrep-backup-"

// FileName is the name of an archive: the host, the time to the second, and four random hex digits, so that two archives never meet.
func FileName(host string, at time.Time) string {
	var r [2]byte
	_, _ = rand.Read(r[:])
	return fmt.Sprintf("sitrep-%s-%s-%s.tar.gz", host, at.UTC().Format("20060102T150405Z"), hex.EncodeToString(r[:]))
}

// Written says where an archive went and how big it is. ModeKept is false when the destination did not give the file the mode 0600, as an
// SMB or NFS share may not.
type Written struct {
	Path     string
	Size     int64
	ModeKept bool
}

// WriteFile makes an archive in dir under name. dir must be an existing folder, and is never made, so that an unmounted share does not turn
// into a folder on the local disk. It is resolved once, links followed, since a share is often reached through one, and every step after
// that uses the resolved path. write runs in a goroutine, and when it has not finished after timeout the temporary file is removed as well as
// it can be and ErrTimeout is returned. The file is made with O_EXCL and mode 0600 under a temporary name and renamed only when it is
// complete and synced, so a half-written archive never has the name of a finished one. A name that exists is not replaced.
func WriteFile(dir, name string, timeout time.Duration, write func(io.Writer) error) (Written, error) {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return Written{}, fmt.Errorf("%s is not a folder that exists (it is never made)", dir)
	}
	if fi, err := os.Stat(real); err != nil || !fi.IsDir() {
		return Written{}, fmt.Errorf("%s is not a folder", dir)
	}
	var r [4]byte
	if _, err := rand.Read(r[:]); err != nil {
		return Written{}, err
	}
	tmp := filepath.Join(real, TempPrefix+hex.EncodeToString(r[:])+".tmp")
	final := filepath.Join(real, name)
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return Written{}, fmt.Errorf("cannot write in %s: %w", dir, err)
	}
	type outcome struct {
		w   Written
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		o := outcome{}
		fail := func(err error) {
			f.Close()
			os.Remove(tmp)
			o.err = err
			done <- o
		}
		if err := write(f); err != nil {
			fail(err)
			return
		}
		if err := f.Sync(); err != nil {
			fail(err)
			return
		}
		fi, err := f.Stat()
		if err != nil {
			fail(err)
			return
		}
		if err := f.Close(); err != nil {
			os.Remove(tmp)
			o.err = err
			done <- o
			return
		}
		if _, err := os.Lstat(final); err == nil {
			os.Remove(tmp)
			o.err = fmt.Errorf("%s exists already", name)
			done <- o
			return
		}
		if err := os.Rename(tmp, final); err != nil {
			os.Remove(tmp)
			o.err = err
			done <- o
			return
		}
		o.w = Written{Path: final, Size: fi.Size(), ModeKept: fi.Mode().Perm() == 0o600}
		done <- o
	}()
	select {
	case o := <-done:
		return o.w, o.err
	case <-time.After(timeout):
		go os.Remove(tmp) // it may stall as well; the process is about to end
		return Written{}, ErrTimeout
	}
}
