// Package backup makes an archive of the state that matters: the queues, the inbox, the names of sessions, and the notes that say what a
// queue was for. See docs/BACKUP.md. It reads the state folder and changes nothing in it. The archive is a gzipped tar with a manifest
// first, and its names are a fixed set, so that a restore can accept nothing else.
package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/migrate"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// FormatVersion is the version of the archive that this package writes and reads.
const FormatVersion = 1

// MaxName is the longest name an archive may hold, in bytes. A session whose names would be longer is left out.
const MaxName = 128

// SessionFiles are the files of a session that are saved. The others (state, count, stamp, pending, lock, nudge, context, blocked, snooze)
// describe a moment that has passed.
var SessionFiles = []string{"alias", "cwd", "notes", "pinned", "queue"}

// LogFiles are the files of the history log that are saved.
var LogFiles = []string{"log/current.jsonl", "log/previous.jsonl"}

// Per-file limits: a queue is at most 4 MiB, a log file 10 MiB.
const (
	maxQueueFile = queue.MaxFileBytes + 4096 // a queue file may pass its limit by its last item
	maxLogFile   = 10 << 20
	maxSmallFile = 1 << 20
)

// ErrOldLayout says the state folder is still in the layout of before 0.5.0, which sitrep migrate moves.
var ErrOldLayout = errors.New("the state folder is still in the old layout: run 'sitrep migrate' first")

// ErrNoState says there is no state folder to save.
var ErrNoState = errors.New("there is no state folder to back up")

// File is one file of the archive.
type File struct {
	Name string
	Data []byte
}

// Stats says what was saved.
type Stats struct {
	Sessions   int      // sessions with their files
	InboxItems int      // items in the inbox
	QueueItems int      // items in the queues of the sessions
	Files      int      // files, the manifest apart
	HasLog     bool     // the history log is in the archive
	HasConf    bool     // sitrep.conf is in the archive
	Bytes      int      // their size together
	Skipped    []string // what could not be saved, and why: a link, a file that is not regular, a name that is too long
}

// Entry is one file in the manifest.
type Entry struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest is the first file of an archive. It says what the archive holds, and checks its integrity and nothing else: whoever makes an
// archive can make a manifest that matches it.
type Manifest struct {
	Version int     `json:"version"`
	Sitrep  string  `json:"sitrep"`
	Host    string  `json:"host"`
	Time    string  `json:"time"`
	Files   []Entry `json:"files"`
}

// countItems is the number of non-empty lines.
func countItems(b []byte) int {
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}

// longestSessionFile is the longest name of a file of a session that is saved, which sets how long a session id may be.
func longestSessionFile() string {
	longest := ""
	for _, n := range SessionFiles {
		if len(n) > len(longest) {
			longest = n
		}
	}
	return longest
}

// Collect reads the files to be saved. The queues, the inbox and the names of the sessions are read under the folder's lock, which is
// released before it returns, so that a move between two queues is in the copy once and never twice or not at all. The history log is
// read under its own lock, which keeps it from rolling to its second file between the two reads. withLog says whether to save the log.
func Collect(st state.Store, withLog bool) ([]File, Stats, error) {
	var s Stats
	if fi, err := os.Stat(st.Dir); err != nil || !fi.IsDir() {
		return nil, s, ErrNoState
	}
	if r := migrate.Run(st, true); r.Moved+r.Merged+r.Left > 0 {
		return nil, s, ErrOldLayout
	}
	var files []File
	skip := func(name string, err error) { s.Skipped = append(s.Skipped, fmt.Sprintf("%s: %v", name, err)) }
	read := func(path, name string, max int64, follow bool) {
		rd := state.ReadFile
		if follow {
			rd = state.ReadFileFollow
		}
		b, err := rd(path, max+1)
		switch {
		case os.IsNotExist(err):
		case err != nil:
			skip(name, err)
		case int64(len(b)) > max:
			skip(name, errors.New("too large"))
		default:
			files = append(files, File{Name: name, Data: b})
		}
	}

	unlock, err := st.Lock()
	if err != nil {
		return nil, s, err
	}
	read(st.Path(state.Inbox, "queue"), "inbox.queue", maxQueueFile, false)
	for _, f := range files {
		s.InboxItems = countItems(f.Data)
	}
	seen := map[string]state.ID{}
	for _, id := range st.SessionFolders() {
		if len("sessions/"+string(id)+"/"+longestSessionFile()) > MaxName {
			skip("sessions/"+string(id), errors.New("the name is too long"))
			continue
		}
		// two ids that differ only in case are two folders here and one on a disk that ignores case, so a restore refuses them
		if other, dup := seen[strings.ToLower(string(id))]; dup {
			skip("sessions/"+string(id), fmt.Errorf("it differs from %s only in case", other))
			continue
		}
		seen[strings.ToLower(string(id))] = id
		before := len(files)
		for _, name := range SessionFiles {
			max := int64(maxSmallFile)
			if name == "queue" {
				max = maxQueueFile
			}
			read(st.Path(id, name), "sessions/"+string(id)+"/"+name, max, false)
		}
		if len(files) > before {
			s.Sessions++
		}
		for _, f := range files[before:] {
			if strings.HasSuffix(f.Name, "/queue") {
				s.QueueItems += countItems(f.Data)
			}
		}
	}
	unlock()
	read(filepath.Join(st.Dir, "sitrep.conf"), "sitrep.conf", maxSmallFile, true) // a link on purpose, maybe on a slow disk: not under the lock

	if withLog {
		logDir := filepath.Join(st.Dir, "log")
		if fi, err := os.Lstat(logDir); err == nil && fi.IsDir() {
			unlockLog, err := state.Lock(filepath.Join(logDir, "lock"))
			if err != nil {
				return nil, s, fmt.Errorf("the history log is busy: %w", err)
			}
			for _, name := range LogFiles {
				read(filepath.Join(st.Dir, filepath.FromSlash(name)), name, maxLogFile, false)
			}
			unlockLog()
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	for _, f := range files {
		s.Files++
		s.Bytes += len(f.Data)
		s.HasLog = s.HasLog || strings.HasPrefix(f.Name, "log/")
		s.HasConf = s.HasConf || f.Name == "sitrep.conf"
	}
	return files, s, nil
}

// NewManifest describes files.
func NewManifest(files []File, sitrepVersion, host string, at time.Time) Manifest {
	m := Manifest{Version: FormatVersion, Sitrep: sitrepVersion, Host: host, Time: at.UTC().Format(time.RFC3339)}
	for _, f := range files {
		sum := sha256.Sum256(f.Data)
		m.Files = append(m.Files, Entry{Name: f.Name, Size: int64(len(f.Data)), SHA256: hex.EncodeToString(sum[:])})
	}
	return m
}

// Write writes the archive: the manifest first, then the files, in a single gzip member of regular entries with mode 0600.
func Write(w io.Writer, m Manifest, files []File, at time.Time) error {
	mb, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	put := func(name string, data []byte) error {
		h := &tar.Header{Typeflag: tar.TypeReg, Name: name, Size: int64(len(data)), Mode: 0o600, ModTime: at.UTC(), Format: tar.FormatUSTAR}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		_, err := tw.Write(data)
		return err
	}
	if err := put("manifest.json", append(mb, '\n')); err != nil {
		return err
	}
	for _, f := range files {
		if err := put(f.Name, f.Data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// Bytes is the archive in memory.
func Bytes(m Manifest, files []File, at time.Time) ([]byte, error) {
	var b bytes.Buffer
	if err := Write(&b, m, files, at); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
