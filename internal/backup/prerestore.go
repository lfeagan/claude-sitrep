package backup

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/state"
)

// KeepPreRestore is how many archives of the state as it was before a replace are kept: the newest.
const KeepPreRestore = 3

const preRestorePrefix = "pre-restore-"

// PreRestore saves the present state in <state>/backups, so that a replace can be undone by a restore of that archive. It returns the path,
// or "" when there is no state to save. The folder is owner-only and is never a link; the file is made as every archive is. The newest
// KeepPreRestore archives stay, and the older ones are removed, each by its own name.
func PreRestore(st state.Store, o ApplyOptions) (string, error) {
	files, stats, err := Collect(st, true)
	if err == ErrNoState {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	// What a replace overwrites must be in the archive that undoes it. A queue or a log file that could not be saved (a link, a file that is
	// not regular, one that is too large) is named, and nothing is changed.
	for _, s := range stats.Skipped {
		if strings.Contains(s, "queue") || strings.Contains(s, "log/") {
			return "", fmt.Errorf("the present state cannot be saved whole, so it is not replaced: %s", s)
		}
	}
	// and the archive must be one that a restore accepts
	sessions := map[string]bool{}
	total := 0
	for _, f := range files {
		total += len(f.Data)
		if k, id, _ := classify(f.Name); k == kindSession {
			sessions[string(id)] = true
		}
	}
	if len(files)+1 > MaxEntries || len(sessions) > MaxSessions || total > MaxExpanded {
		return "", errors.New("the present state is too large to be saved in an archive that a restore would accept, so it is not replaced")
	}
	dir := filepath.Join(st.Dir, "backups")
	if err := os.Mkdir(dir, state.DirMode); err != nil && !os.IsExist(err) {
		return "", err
	}
	if fi, err := os.Lstat(dir); err != nil || !fi.IsDir() {
		return "", fmt.Errorf("%s is not a folder", dir)
	}
	_ = os.Chmod(dir, state.DirMode) // an existing folder loses its group and other permissions, and is never made wider
	var r [2]byte
	_, _ = rand.Read(r[:])
	name := fmt.Sprintf("%s%s-%s.tar.gz", preRestorePrefix, o.Now.UTC().Format("20060102T150405Z"), hex.EncodeToString(r[:]))
	m := NewManifest(files, o.Version, o.Host, o.Now)
	w, err := WriteFile(dir, name, 60*time.Second, func(w io.Writer) error { return Write(w, m, files, o.Now) })
	if err != nil {
		return "", err
	}
	prunePreRestore(dir, filepath.Base(w.Path))
	return w.Path, nil
}

// prunePreRestore removes the oldest archives of the state before a replace, past KeepPreRestore. Only regular files with the name that
// PreRestore makes are touched, each by its own path, and nothing is walked.
func prunePreRestore(dir, keep string) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range ents {
		if e.Type().IsRegular() && strings.HasPrefix(e.Name(), preRestorePrefix) && strings.HasSuffix(e.Name(), ".tar.gz") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	stay := map[string]bool{keep: true} // the one just written stays, whatever the clock says of its name, and the newest of the others with it
	for i := len(names) - 1; i >= 0 && len(stay) < KeepPreRestore; i-- {
		stay[names[i]] = true
	}
	for _, n := range names {
		if !stay[n] {
			_ = os.Remove(filepath.Join(dir, n))
		}
	}
}
