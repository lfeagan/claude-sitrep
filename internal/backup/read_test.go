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
	name   string
	body   []byte
	typ    byte
	link   string
	pax    map[string]string
	format tar.Format // the format of the header; USTAR when not set
	notIn  bool       // left out of the manifest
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
		if e.format != 0 {
			h.Format = e.format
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

// bad is an archive that must be refused, and what the refusal must say, so that a case cannot pass for a reason it was not written for.
type bad struct {
	data []byte
	want string
}

func TestHostileArchivesAreRefusedWhole(t *testing.T) {
	zeros := func(n int) string { return strings.Repeat("\x00", n) }
	plain, name, twice, listed := "not a plain file entry", "not a name that sitrep backup makes", "appears twice", "does not match the manifest"
	one := func(e ent, mf func(*Manifest)) []byte { return build(t, []ent{e}, mf, nil, nil) }
	x := good("inbox.queue", "x\n")
	cases := map[string]bad{
		"a symlink":                          {one(ent{name: "inbox.queue", typ: tar.TypeSymlink, link: "/etc/passwd"}, nil), plain},
		"a hard link":                        {one(ent{name: "inbox.queue", typ: tar.TypeLink, link: "sitrep.conf"}, nil), plain},
		"a device":                           {one(ent{name: "inbox.queue", typ: tar.TypeChar}, nil), plain},
		"a folder":                           {one(ent{name: "sessions/", typ: tar.TypeDir}, nil), plain},
		"a pax record":                       {one(ent{name: "inbox.queue", body: []byte("x\n"), typ: tar.TypeReg, pax: map[string]string{"comment": "hi"}}, nil), plain},
		"a gnu long name":                    {one(ent{name: "sessions/" + strings.Repeat("a", 120) + "/queue", body: []byte("x\n"), typ: tar.TypeReg, format: tar.FormatGNU}, nil), plain},
		"a dot dot name":                     {one(good("../inbox.queue", "x\n"), nil), name},
		"a name in the root":                 {one(good("/etc/passwd", "x\n"), nil), name},
		"a control character":                {one(good("sessions/abc123/q\x07ueue", "x\n"), nil), name},
		"a long name":                        {one(good("sessions/"+strings.Repeat("a", 125)+"/queue", "x\n"), nil), name},
		"a repeated name":                    {build(t, []ent{x, good("inbox.queue", "y\n")}, nil, nil, nil), twice},
		"names by case":                      {build(t, []ent{good("sessions/ABC123/queue", "x\n"), good("sessions/abc123/queue", "y\n")}, nil, nil, nil), twice},
		"an unknown name":                    {one(good("bin/sitrep", "x\n"), nil), name},
		"a session file that is not saved":   {one(good("sessions/abc123/state", "working\n"), nil), name},
		"inbox as a session":                 {one(good("sessions/inbox/queue", "x\n"), nil), name},
		"a bad session id":                   {one(good("sessions/bad id/queue", "x\n"), nil), name},
		"a nested name":                      {one(good("sessions/abc123/sub/queue", "x\n"), nil), name},
		"a file that is not in the manifest": {one(ent{name: "inbox.queue", body: []byte("x\n"), typ: tar.TypeReg, notIn: true}, nil), "is not in the manifest"},
		"a wrong checksum":                   {one(x, func(m *Manifest) { m.Files[0].SHA256 = strings.Repeat("0", 64) }), listed},
		"a wrong size":                       {one(x, func(m *Manifest) { m.Files[0].Size = 99 }), listed},
		"a manifest of version 2":            {one(x, func(m *Manifest) { m.Version = 2 }), "update sitrep"},
		"a manifest of version 0":            {one(x, func(m *Manifest) { m.Version = 0 }), "it is version 0"},
		"a listed file that is not there": {one(x, func(m *Manifest) {
			m.Files = append(m.Files, Entry{Name: "sitrep.conf", Size: 1, SHA256: strings.Repeat("0", 64)})
		}), "which is not in the archive"},
		"the manifest listing itself":       {one(x, func(m *Manifest) { m.Files = append(m.Files, Entry{Name: "manifest.json"}) }), "the manifest lists"},
		"the manifest listing a name twice": {one(x, func(m *Manifest) { m.Files = append(m.Files, m.Files[0]) }), "twice"},
		"a manifest that is not first":      {build(t, []ent{x, good("manifest.json", "{}")}, nil, nil, nil), "must be the first entry"},
		"no manifest":                       {build(t, []ent{good("none", ""), x}, nil, nil, nil), "must be the first entry"},
		"a queue that is too large":         {one(good("inbox.queue", zeros(5<<20)), nil), "is larger than"},
		"data after the tar":                {build(t, []ent{x}, nil, []byte("hidden payload"), nil), "data after the end"},
		"too much padding":                  {build(t, []ent{x}, nil, make([]byte, 2<<20), nil), "too much after the end"},
		"a second gzip member":              {build(t, []ent{x}, nil, nil, build(t, []ent{good("inbox.queue", "y\n")}, nil, nil, nil)), "data after the end"},
		"bytes after the gzip":              {build(t, []ent{x}, nil, nil, []byte("trailing")), "data after the end"},
		"not gzip":                          {[]byte("this is not an archive"), "not gzip"},
		"nothing":                           {nil, "not gzip"},
	}
	// the manifest of this one is made by hand: version 1, with a field that does not exist
	files := []File{{Name: "inbox.queue", Data: []byte("x\n")}}
	mb, _ := json.Marshal(NewManifest(files, "1", "h", at))
	mb = append(mb[:len(mb)-1], []byte(`,"extra":1}`)...)
	cases["an unknown manifest field"] = bad{build(t, []ent{good("manifest.json", string(mb)), x}, nil, nil, nil), "unknown field"}
	// too many bytes together, though each file is allowed: 13 queues of 4 MiB make more than 48 MiB
	var big []ent
	for i := 0; i < 13; i++ {
		big = append(big, good(fmt.Sprintf("sessions/s%04d/queue", i), zeros(4<<20)))
	}
	cases["too much when expanded"] = bad{build(t, big, nil, nil, nil), "expands to more than"}
	cases["more than 500 sessions"] = bad{build(t, many("sessions/s%04d/notes", 501), nil, nil, nil), "more than 500 sessions"}
	for name, c := range cases {
		_, err := Read(bytes.NewReader(c.data))
		if err == nil {
			t.Errorf("%s: read", name)
		} else if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: refused for the wrong reason: %v (want %q)", name, err, c.want)
		}
	}
	// a truncated archive
	good1 := build(t, []ent{good("inbox.queue", "x\n"), good("sitrep.conf", "y\n")}, nil, nil, nil)
	if _, err := Read(bytes.NewReader(good1[:len(good1)/2])); err == nil {
		t.Error("a truncated archive was read")
	}
}

func TestTheLargestLegalArchiveIsRead(t *testing.T) {
	var entries []ent
	for i := 0; i < MaxSessions; i++ {
		for _, f := range SessionFiles {
			entries = append(entries, good(fmt.Sprintf("sessions/s%04d/%s", i, f), "x\n"))
		}
	}
	entries = append(entries, good("inbox.queue", "x\n"), good("sitrep.conf", "x\n"), good("log/current.jsonl", "{}\n"), good("log/previous.jsonl", "{}\n"))
	if _, err := Read(bytes.NewReader(build(t, entries, nil, nil, nil))); err != nil {
		t.Errorf("500 sessions of five files, and the rest, are the most a backup can make: %v", err)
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
