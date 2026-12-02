package live

import (
	"time"

	"github.com/lfeagan/claude-sitrep/internal/state"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const (
	oldID = "4c792f00-b4c4-4360-bd7f-72c57d160cf2"
	midID = "5d8a3f11-0000-4000-8000-000000000001"
	newID = "11b043a7-d909-47d3-b17e-4a7d4149b616"
)

func TestResumeTarget(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"claude", "--resume", oldID}, oldID},
		{[]string{"/opt/homebrew/bin/claude", "-r", oldID}, oldID},
		{[]string{"claude", "--model", "x", "--resume=" + oldID}, oldID},
		{[]string{"claude", "--resume"}, ""},
		{[]string{"claude", "--resume", oldID, "--fork-session", "--session-id", newID}, ""},
		{[]string{"claude", "--fork-session", "-r", oldID}, ""},
		{[]string{"claude", "attach", oldID}, ""},
		{[]string{"vim", "--resume", oldID}, ""},
		{nil, ""},
	} {
		if got := resumeTarget(c.args); got != c.want {
			t.Errorf("resumeTarget(%v) = %q, want %q", c.args, got, c.want)
		}
	}
}

func TestClientsOfBackgroundSessions(t *testing.T) {
	set := Set{OK: true, Entries: []Entry{{ID: newID, PID: 5, Bg: true}, {ID: "fgfgfgfg", PID: 6}}}
	links := map[string]string{oldID: midID, midID: newID}
	next := func(id string) (string, bool) { to, ok := links[id]; return to, ok }
	procs := ParseProcs(`
200 1 claude attach 11b043a7
300 1 claude --resume ` + oldID + `
301 1 claude --resume ` + newID + `
302 1 claude --resume ffffffff-0000-4000-8000-000000000000
303 1 claude --resume fgfgfgfg
`)
	got := Clients(procs, set, next)
	if want := map[string][]int{newID: {200, 300, 301}}; !reflect.DeepEqual(got, want) {
		t.Errorf("clients = %v, want %v", got, want)
	}
	// a loop of links ends, and a session that is not in the background gets no client
	loop := func(id string) (string, bool) { return oldID, true }
	if got := Clients(ParseProcs("300 1 claude --resume "+oldID+"\n"), set, loop); len(got) != 0 {
		t.Errorf("a loop reaches nothing: %v", got)
	}
}

func TestContinuedInReadsTheEndOfAnOldTranscript(t *testing.T) {
	cfg := t.TempDir()
	dir := filepath.Join(cfg, "projects", "-p")
	os.MkdirAll(dir, 0o755)
	body := `{"type":"user","message":{"content":"hi"}}` + "\n" +
		`{"type":"continued-in","sessionId":"` + oldID + `","continuedInSessionId":"` + newID + `"}` + "\n" +
		`{"type":"last-prompt","lastPrompt":"x"}` + "\n"
	os.WriteFile(filepath.Join(dir, oldID+".jsonl"), []byte(body), 0o600)
	if to, ok := ContinuedIn(cfg, oldID); !ok || to != newID {
		t.Errorf("ContinuedIn = %q, %v", to, ok)
	}
	if _, ok := ContinuedIn(cfg, newID); ok {
		t.Error("a transcript that was not continued has no link")
	}
	if _, ok := ContinuedIn(cfg, "../../etc/passwd"); ok {
		t.Error("an id that is not an id is refused")
	}
	// a link in place of the transcript is not followed
	os.Remove(filepath.Join(dir, oldID+".jsonl"))
	os.WriteFile(filepath.Join(cfg, "elsewhere"), []byte(body), 0o600)
	os.Symlink(filepath.Join(cfg, "elsewhere"), filepath.Join(dir, oldID+".jsonl"))
	if _, ok := ContinuedIn(cfg, oldID); ok {
		t.Error("a link is not a transcript")
	}
}

func TestContinuesFollowsTheLinks(t *testing.T) {
	cfg := t.TempDir()
	dir := filepath.Join(cfg, "projects", "-p")
	os.MkdirAll(dir, 0o755)
	link := func(from, to string) {
		os.WriteFile(filepath.Join(dir, from+".jsonl"), []byte(`{"type":"continued-in","continuedInSessionId":"`+to+`"}`+"\n"), 0o600)
	}
	link(oldID, midID)
	link(midID, newID)
	next := func(id string) (string, bool) { return ContinuedIn(cfg, id) }
	if !Continues(next, oldID, newID) || !Continues(next, midID, newID) {
		t.Error("the chain leads to the new id")
	}
	if Continues(next, newID, oldID) || Continues(next, oldID, "ffffffff") {
		t.Error("links lead one way, and only where they say")
	}
	link(newID, oldID) // a loop ends
	if Continues(next, oldID, "ffffffff") {
		t.Error("a loop reaches nothing")
	}
}

// TestNextFollowsAResumeThenAnAdoptLink is the case of docs/ADOPT-LINK.md: a tab resumed A into the background as B, a /clear in B started C,
// and C adopted B.
func TestNextFollowsAResumeThenAnAdoptLink(t *testing.T) {
	const a, b, c = oldID, midID, newID
	cfg := t.TempDir()
	dir := filepath.Join(cfg, "projects", "-p")
	os.MkdirAll(dir, 0o755)
	write := func(id, body string, at time.Time) {
		p := filepath.Join(dir, id+".jsonl")
		os.WriteFile(p, []byte(body+"\n"), 0o600)
		os.Chtimes(p, at, at)
	}
	then := time.Now().Add(-time.Hour)
	write(a, `{"type":"continued-in","continuedInSessionId":"`+b+`"}`, then)
	write(b, `{"type":"user","message":{"content":"before the clear"}}`, then)
	st := state.Store{Dir: t.TempDir()}
	st.SetContinued(b, c)
	live := map[string]bool{c: true}
	isLive := func(id string) bool { return live[id] }
	next := func(id string) (string, bool) { return Next(cfg, st, isLive, id) }

	set := Set{OK: true, Entries: []Entry{{ID: c, PID: 5, Bg: true}}}
	procs := ParseProcs("300 1 claude --resume " + a + "\n")
	if got := Clients(procs, set, next); !reflect.DeepEqual(got, map[string][]int{c: {300}}) {
		t.Errorf("the tab that resumed %s shows %s: %v", a[:4], c[:4], got)
	}
	if !Continues(next, a, c) {
		t.Error("a went on as c, through the resume and the adopt")
	}
	// a resume of b first: Claude Code's own record wins over the adopt link
	write(b, `{"type":"continued-in","continuedInSessionId":"ffffffff-0000-4000-8000-000000000000"}`, then)
	if to, _ := next(b); to != "ffffffff-0000-4000-8000-000000000000" {
		t.Errorf("continued-in first: %q", to)
	}
	write(b, `{"type":"user","message":{"content":"before the clear"}}`, then)
	// the user went back to b: live again, or written to since the link, and the link no longer holds
	live[b] = true
	if _, ok := next(b); ok {
		t.Error("a live old session is its own")
	}
	live[b] = false
	write(b, `{"type":"user","message":{"content":"back again"}}`, time.Now().Add(time.Hour))
	if _, ok := next(b); ok {
		t.Error("an old session written to after the link is its own")
	}
	if got := Clients(procs, set, next); len(got) != 0 {
		t.Errorf("the tab no longer counts for c: %v", got)
	}
}
