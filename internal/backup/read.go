package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/state"
)

// The limits on an archive that is read. A real one is about half a megabyte, and these are generous against that and small against the
// harm that a hostile one could do.
const (
	MaxCompressed = 16 << 20
	MaxExpanded   = 48 << 20
	MaxEntries    = 2600 // 500 sessions of five files, the inbox, the conf, two log files and the manifest make 2,505
	MaxSessions   = 500
	MaxQueueItems = 5000
	MaxAddedItems = 20000
	maxManifest   = 1 << 20
	tarSlack      = 2 << 20 // the headers and the padding of 2,000 entries, which the sizes of the files do not count
	maxPadding    = 1 << 20
)

// Archive is an archive that has been read and checked: every name is one that a backup makes, every file matches the manifest.
type Archive struct {
	Manifest Manifest
	Files    map[string][]byte
}

// kind says what a name in an archive is.
type kind int

const (
	kindNone kind = iota
	kindManifest
	kindInbox
	kindConf
	kindLog
	kindSession
)

// classify says what an archive name is, and for a session file which session and which file. Only the names that Collect writes are
// accepted, in printable ASCII, no longer than MaxName.
func classify(name string) (k kind, id state.ID, file string) {
	if len(name) == 0 || len(name) > MaxName {
		return kindNone, "", ""
	}
	for i := 0; i < len(name); i++ {
		if name[i] < 0x21 || name[i] > 0x7e {
			return kindNone, "", ""
		}
	}
	switch name {
	case "manifest.json":
		return kindManifest, "", ""
	case "inbox.queue":
		return kindInbox, "", ""
	case "sitrep.conf":
		return kindConf, "", ""
	case "log/current.jsonl", "log/previous.jsonl":
		return kindLog, "", ""
	}
	rest, ok := strings.CutPrefix(name, "sessions/")
	if !ok {
		return kindNone, "", ""
	}
	sid, f, ok := strings.Cut(rest, "/")
	if !ok {
		return kindNone, "", ""
	}
	parsed, err := state.ParseID(sid)
	if err != nil || parsed == state.Inbox {
		return kindNone, "", ""
	}
	for _, n := range SessionFiles {
		if f == n {
			return kindSession, parsed, f
		}
	}
	return kindNone, "", ""
}

// limitOf is the largest a file of this kind may be.
func limitOf(k kind, file string) int64 {
	switch {
	case k == kindLog:
		return maxLogFile
	case k == kindInbox, k == kindSession && file == "queue":
		return maxQueueFile
	}
	return maxSmallFile
}

func refuse(format string, a ...any) error {
	return fmt.Errorf("not a sitrep archive that can be read: "+format, a...)
}

// Read reads and checks an archive, all of it, before anything is done with it. The archive is untrusted and unauthenticated: its manifest
// catches damage and nothing else. Anything that is not exactly what Write makes is refused, and the whole archive with it.
func Read(r io.Reader) (*Archive, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxCompressed+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxCompressed {
		return nil, refuse("it is larger than %d MiB", MaxCompressed>>20)
	}
	br := bytes.NewReader(data)
	gz, err := gzip.NewReader(br)
	if err != nil {
		return nil, refuse("it is not gzip")
	}
	gz.Multistream(false) // a second member is a place to hide data
	tr := tar.NewReader(io.LimitReader(gz, MaxExpanded+tarSlack))

	files := map[string][]byte{}
	lower := map[string]bool{}
	sessions := map[state.ID]bool{}
	var total int64
	for n := 0; ; n++ {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, refuse("%v", err)
		}
		if n >= MaxEntries {
			return nil, refuse("more than %d entries", MaxEntries)
		}
		if h.Typeflag != tar.TypeReg || h.Linkname != "" || len(h.PAXRecords) > 0 || h.Format != tar.FormatUSTAR {
			return nil, refuse("%q is not a plain file entry", clip(h.Name))
		}
		k, id, file := classify(h.Name)
		if k == kindNone {
			return nil, refuse("%q is not a name that sitrep backup makes", clip(h.Name))
		}
		if (n == 0) != (k == kindManifest) {
			return nil, refuse("the manifest must be the first entry, and the only one of its name")
		}
		if _, dup := files[h.Name]; dup || lower[strings.ToLower(h.Name)] {
			return nil, refuse("%q appears twice, or twice but for its case", clip(h.Name))
		}
		lim := int64(maxManifest)
		if k != kindManifest {
			lim = limitOf(k, file)
		}
		if h.Size < 0 || h.Size > lim {
			return nil, refuse("%q is larger than %d bytes", clip(h.Name), lim)
		}
		if total += h.Size; total > MaxExpanded {
			return nil, refuse("it expands to more than %d MiB", MaxExpanded>>20)
		}
		if k == kindSession {
			sessions[id] = true
			if len(sessions) > MaxSessions {
				return nil, refuse("more than %d sessions", MaxSessions)
			}
		}
		body, err := io.ReadAll(io.LimitReader(tr, h.Size))
		if err != nil || int64(len(body)) != h.Size {
			return nil, refuse("%q is cut short", clip(h.Name))
		}
		files[h.Name] = body
		lower[strings.ToLower(h.Name)] = true
	}
	// nothing but the zeros that some tar programs pad with may follow the end of the tar, and nothing may follow the gzip member
	rest, err := io.ReadAll(io.LimitReader(gz, maxPadding+1))
	if err != nil {
		return nil, refuse("%v", err)
	}
	if len(rest) > maxPadding {
		return nil, refuse("there is too much after the end of the archive")
	}
	for _, b := range rest {
		if b != 0 {
			return nil, refuse("there is data after the end of the archive")
		}
	}
	if br.Len() != 0 {
		return nil, refuse("there is data after the end of the archive")
	}
	raw, ok := files["manifest.json"]
	if !ok {
		return nil, refuse("there is no manifest")
	}
	m, err := readManifest(raw)
	if err != nil {
		return nil, err
	}
	if err := checkAgainst(m, files); err != nil {
		return nil, err
	}
	delete(files, "manifest.json")
	return &Archive{Manifest: m, Files: files}, nil
}

// clip shortens a name from an archive for a message.
func clip(s string) string {
	if len(s) > 60 {
		s = s[:60]
	}
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e {
			return '?'
		}
		return r
	}, s)
}

func readManifest(raw []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return m, refuse("the manifest is not valid: %v", err)
	}
	if dec.More() {
		return m, refuse("the manifest has more than one document")
	}
	switch {
	case m.Version > FormatVersion:
		return m, refuse("it is version %d, and this sitrep reads version %d: update sitrep", m.Version, FormatVersion)
	case m.Version != FormatVersion:
		return m, refuse("it is version %d", m.Version)
	}
	return m, nil
}

// checkAgainst makes sure the manifest and the archive say the same thing: every file is listed, with its size and its SHA-256, and every
// name that is listed is there.
func checkAgainst(m Manifest, files map[string][]byte) error {
	listed := map[string]Entry{}
	for _, e := range m.Files {
		if k, _, _ := classify(e.Name); k == kindNone || k == kindManifest {
			return refuse("the manifest lists %q", clip(e.Name))
		}
		if _, dup := listed[e.Name]; dup {
			return refuse("the manifest lists %q twice", clip(e.Name))
		}
		listed[e.Name] = e
	}
	for name, body := range files {
		if name == "manifest.json" {
			continue
		}
		e, ok := listed[name]
		sum := sha256.Sum256(body)
		switch {
		case !ok:
			return refuse("%q is not in the manifest", clip(name))
		case e.Size != int64(len(body)) || !strings.EqualFold(e.SHA256, hex.EncodeToString(sum[:])):
			return refuse("%q does not match the manifest", clip(name))
		}
	}
	for name := range listed {
		if _, ok := files[name]; !ok {
			return refuse("the manifest lists %q, which is not in the archive", clip(name))
		}
	}
	return nil
}
