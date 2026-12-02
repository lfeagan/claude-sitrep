package live

import (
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
	if !Continues(cfg, oldID, newID) || !Continues(cfg, midID, newID) {
		t.Error("the chain leads to the new id")
	}
	if Continues(cfg, newID, oldID) || Continues(cfg, oldID, "ffffffff") {
		t.Error("links lead one way, and only where they say")
	}
	link(newID, oldID) // a loop ends
	if Continues(cfg, oldID, "ffffffff") {
		t.Error("a loop reaches nothing")
	}
}
