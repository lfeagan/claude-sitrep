package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
)

// ent is one entry of a hand-made archive. The manifest is made from the files that are not marked bad.
type ent struct {
	name  string
	body  []byte
	typ   byte
	link  string
	pax   map[string]string
	notIn bool // left out of the manifest
}

func good(name, body string) ent { return ent{name: name, body: []byte(body), typ: tar.TypeReg} }

// build writes an archive the way Write does, except where the test says otherwise: the manifest (made from the entries, or mf if given)
// comes first unless the entries hold it already, and afterGz is bytes after the gzip member.
func build(t *testing.T, ents []ent, mf func(*Manifest), tarTail, gzTail []byte) []byte {
	t.Helper()
	var files []File
	for _, e := range ents {
		if !e.notIn && e.typ == tar.TypeReg && e.name != "manifest.json" {
			files = append(files, File{Name: e.name, Data: e.body})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	m := NewManifest(files, "1.0.0", "host", at)
	if mf != nil {
		mf(&m)
	}
	mb, _ := json.Marshal(m)
	all := ents
	if len(ents) > 0 && ents[0].name == "none" { // the sentinel for an archive with no manifest at all
		all = ents[1:]
	} else if len(ents) == 0 || ents[0].name != "manifest.json" {
		all = append([]ent{good("manifest.json", string(mb))}, ents...)
	}
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for _, e := range all {
		h := &tar.Header{Typeflag: e.typ, Name: e.name, Size: int64(len(e.body)), Mode: 0o600, Linkname: e.link, Format: tar.FormatUSTAR}
		if e.typ != tar.TypeReg {
			h.Size = 0
		}
		if e.pax != nil {
			h.Format, h.PAXRecords = tar.FormatPAX, e.pax
		}
		if len(e.name) > 250 {
			h.Format = tar.FormatPAX
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			tw.Write(e.body)
		}
	}
	tw.Close()
	if tarTail != nil {
		gz.Write(tarTail)
	}
	gz.Close()
	out.Write(gzTail)
	return out.Bytes()
}

func TestAnArchiveWriteMakesIsRead(t *testing.T) {
	st := newStore(t)
	put(t, st, "abc123", "notes", "Objective: x\n")
	put(t, st, "abc123", "queue", "a\nb\n")
	put(t, st, "abc123", "alias", "deck\n")
	files, _, err := Collect(st, true)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Bytes(NewManifest(files, "1.0.6", "h", at), files, at)
	if err != nil {
		t.Fatal(err)
	}
	a, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if string(a.Files["sessions/abc123/queue"]) != "a\nb\n" || a.Manifest.Host != "h" || len(a.Files) != len(files) {
		t.Errorf("%+v", a.Manifest)
	}
}

func TestHandMadeGoodArchiveIsRead(t *testing.T) {
	data := build(t, []ent{good("inbox.queue", "x\n"), good("sessions/abc123/queue", "y\n")}, nil, nil, nil)
	if _, err := Read(bytes.NewReader(data)); err != nil {
		t.Fatalf("the builder makes what Read accepts: %v", err)
	}
}

func many(prefix string, n int) []ent {
	var out []ent
	for i := 0; i < n; i++ {
		out = append(out, good(fmt.Sprintf(prefix, i), "x\n"))
	}
	return out
}

func TestHostileArchivesAreRefusedWhole(t *testing.T) {
	zeros := func(n int) string { return strings.Repeat("\x00", n) }
	cases := map[string][]byte{
		"a symlink":                              build(t, []ent{{name: "inbox.queue", typ: tar.TypeSymlink, link: "/etc/passwd"}}, nil, nil, nil),
		"a hard link":                            build(t, []ent{{name: "inbox.queue", typ: tar.TypeLink, link: "sitrep.conf"}}, nil, nil, nil),
		"a device":                               build(t, []ent{{name: "inbox.queue", typ: tar.TypeChar}}, nil, nil, nil),
		"a folder":                               build(t, []ent{{name: "sessions/", typ: tar.TypeDir}}, nil, nil, nil),
		"a pax record":                           build(t, []ent{{name: "inbox.queue", body: []byte("x\n"), typ: tar.TypeReg, pax: map[string]string{"comment": "hi"}}}, nil, nil, nil),
		"a dot dot name":                         build(t, []ent{good("../inbox.queue", "x\n")}, nil, nil, nil),
		"a name in the root":                     build(t, []ent{good("/etc/passwd", "x\n")}, nil, nil, nil),
		"a control character":                    build(t, []ent{good("sessions/abc123/q\x07ueue", "x\n")}, nil, nil, nil),
		"a long name":                            build(t, []ent{good("sessions/"+strings.Repeat("a", 125)+"/queue", "x\n")}, nil, nil, nil),
		"a repeated name":                        build(t, []ent{good("inbox.queue", "x\n"), good("inbox.queue", "y\n")}, nil, nil, nil),
		"names by case":                          build(t, []ent{good("sessions/ABC123/queue", "x\n"), good("sessions/abc123/queue", "y\n")}, nil, nil, nil),
		"an unknown name":                        build(t, []ent{good("bin/sitrep", "x\n")}, nil, nil, nil),
		"a session file that is not saved":       build(t, []ent{good("sessions/abc123/state", "working\n")}, nil, nil, nil),
		"inbox as a session":                     build(t, []ent{good("sessions/inbox/queue", "x\n")}, nil, nil, nil),
		"a bad session id":                       build(t, []ent{good("sessions/bad id/queue", "x\n")}, nil, nil, nil),
		"a nested name":                          build(t, []ent{good("sessions/abc123/sub/queue", "x\n")}, nil, nil, nil),
		"a file that the manifest does not list": build(t, []ent{{name: "inbox.queue", body: []byte("x\n"), typ: tar.TypeReg, notIn: true}}, nil, nil, nil),
		"a wrong checksum":                       build(t, []ent{good("inbox.queue", "x\n")}, func(m *Manifest) { m.Files[0].SHA256 = strings.Repeat("0", 64) }, nil, nil),
		"a wrong size":                           build(t, []ent{good("inbox.queue", "x\n")}, func(m *Manifest) { m.Files[0].Size = 99 }, nil, nil),
		"a manifest of version 2":                build(t, []ent{good("inbox.queue", "x\n")}, func(m *Manifest) { m.Version = 2 }, nil, nil),
		"a manifest of version 0":                build(t, []ent{good("inbox.queue", "x\n")}, func(m *Manifest) { m.Version = 0 }, nil, nil),
		"a listed file that is not there": build(t, []ent{good("inbox.queue", "x\n")}, func(m *Manifest) {
			m.Files = append(m.Files, Entry{Name: "sitrep.conf", Size: 1, SHA256: strings.Repeat("0", 64)})
		}, nil, nil),
		"the manifest listing itself":       build(t, []ent{good("inbox.queue", "x\n")}, func(m *Manifest) { m.Files = append(m.Files, Entry{Name: "manifest.json"}) }, nil, nil),
		"the manifest listing a name twice": build(t, []ent{good("inbox.queue", "x\n")}, func(m *Manifest) { m.Files = append(m.Files, m.Files[0]) }, nil, nil),
		"a manifest that is not first":      build(t, []ent{good("inbox.queue", "x\n"), good("manifest.json", "{}")}, nil, nil, nil),
		"no manifest":                       build(t, []ent{good("none", ""), good("inbox.queue", "x\n")}, nil, nil, nil),
		"a queue that is too large":         build(t, []ent{good("inbox.queue", zeros(5<<20))}, nil, nil, nil),
		"data after the tar":                build(t, []ent{good("inbox.queue", "x\n")}, nil, []byte("hidden payload"), nil),
		"a second gzip member":              build(t, []ent{good("inbox.queue", "x\n")}, nil, nil, build(t, []ent{good("inbox.queue", "y\n")}, nil, nil, nil)),
		"bytes after the gzip":              build(t, []ent{good("inbox.queue", "x\n")}, nil, nil, []byte("trailing")),
		"not gzip":                          []byte("this is not an archive"),
		"nothing":                           {},
	}
	// the manifest of this one is built by hand: version 1 with a field that does not exist
	var raw []byte
	{
		files := []File{{Name: "inbox.queue", Data: []byte("x\n")}}
		m := NewManifest(files, "1", "h", at)
		mb, _ := json.Marshal(m)
		mb = append(mb[:len(mb)-1], []byte(`,"extra":1}`)...)
		raw = build(t, []ent{good("manifest.json", string(mb)), good("inbox.queue", "x\n")}, nil, nil, nil)
	}
	cases["an unknown manifest field"] = raw
	// too many bytes together, though each file is allowed: 13 queues of 4 MiB make more than 48 MiB
	var big []ent
	for i := 0; i < 13; i++ {
		big = append(big, good(fmt.Sprintf("sessions/s%04d/queue", i), zeros(4<<20)))
	}
	cases["too much when expanded"] = build(t, big, nil, nil, nil)
	var entries []ent // 401 sessions of five files: more than 2000 entries, and fewer than 501 sessions
	for i := 0; i < 401; i++ {
		for _, f := range SessionFiles {
			entries = append(entries, good(fmt.Sprintf("sessions/s%04d/%s", i, f), "x\n"))
		}
	}
	cases["more than 2000 entries"] = build(t, entries, nil, nil, nil)
	cases["more than 500 sessions"] = build(t, many("sessions/s%04d/notes", 501), nil, nil, nil)
	for name, data := range cases {
		if _, err := Read(bytes.NewReader(data)); err == nil {
			t.Errorf("%s: read", name)
		} else if testing.Verbose() {
			t.Logf("%-40s %v", name, err)
		}
	}
	// a truncated archive
	good1 := build(t, []ent{good("inbox.queue", "x\n"), good("sitrep.conf", "y\n")}, nil, nil, nil)
	if _, err := Read(bytes.NewReader(good1[:len(good1)/2])); err == nil {
		t.Error("a truncated archive was read")
	}
}

func TestAnArchiveIsRefusedWhenItIsTooLargeCompressed(t *testing.T) {
	if _, err := Read(bytes.NewReader(make([]byte, MaxCompressed+1))); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Errorf("%v", err)
	}
}

func TestZeroPaddingAfterTheTarIsAllowed(t *testing.T) {
	data := build(t, []ent{good("inbox.queue", "x\n")}, nil, make([]byte, 8192), nil)
	if _, err := Read(bytes.NewReader(data)); err != nil {
		t.Errorf("some tar programs pad with zeros: %v", err)
	}
}
