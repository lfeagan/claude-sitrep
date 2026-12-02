package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/clock"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// adoptHome has an ended session c5d05701 with two items, the name deck and a pinned Objective, and a running one, dfc08fd7, that is new.
func adoptHome(t *testing.T) (string, state.Store) {
	t.Helper()
	home := t.TempDir()
	st := state.Open(home)
	for _, id := range []string{"c5d05701", "dfc08fd7"} {
		if err := st.WriteFile(st.Path(state.ID(id), "notes"), []byte("Objective: x\n")); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"add", "c5d0", "one"}, {"add", "c5d0", "two"}, {"alias", "c5d0", "deck"}, {"pin", "c5d0", "ship it"}} {
		if code, _, errs := run(t, home, args...); code != 0 {
			t.Fatalf("%v: %q", args, errs)
		}
	}
	st.WriteFile(st.Path("c5d05701", "state"), []byte("ended\n"))
	st.WriteFile(st.Path("dfc08fd7", "state"), []byte("working\n"))
	return home, st
}

func runAs(t *testing.T, home, session string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	e := Env{Home: home, Getenv: func(k string) string {
		if k == "CLAUDE_CODE_SESSION_ID" {
			return session
		}
		return ""
	}, Stdout: &out, Stderr: &errb, Clock: clock.Real{}}
	code := Run(args, e)
	return code, out.String(), errb.String()
}

func TestAdoptTakesWhatAnEndedSessionLeft(t *testing.T) {
	home, st := adoptHome(t)
	code, out, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0", "--dry-run")
	want := "would move 2 items from c5d0 to dfc0\nwould move the name 'deck' from c5d0 to dfc0\nwould move the pinned Objective from c5d0 to dfc0\n"
	if code != 0 || out != want {
		t.Fatalf("dry run: %d %q %q", code, out, errs)
	}
	if st.Alias("c5d05701") != "deck" || st.Alias("dfc08fd7") != "" {
		t.Error("the dry run moved the name")
	}
	code, out, errs = runAs(t, home, "dfc08fd7", "adopt", "c5d0")
	want = "moved 2 items from c5d0 to dfc0\nmoved the name 'deck' from c5d0 to dfc0\nmoved the pinned Objective from c5d0 to dfc0\n"
	if code != 0 || out != want {
		t.Fatalf("adopt: %d %q %q", code, out, errs)
	}
	if code, out, _ := run(t, home, "ls", "deck"); code != 0 || !strings.Contains(out, "1. one") || !strings.Contains(out, "2. two") || !strings.Contains(out, "Objective: ship it") {
		t.Errorf("ls: %d %q", code, out)
	}
	if code, out, _ := run(t, home, "ls", "c5d0"); code != 0 || !strings.Contains(out, "(queue empty)") {
		t.Errorf("the old queue: %q", out)
	}
	if code, _, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0"); code != 1 || errs != "sitrep: nothing to adopt\n" {
		t.Errorf("again: %d %q", code, errs)
	}
}

func TestAdoptNamesTheTargetWhenAsked(t *testing.T) {
	home, _ := adoptHome(t)
	if code, out, errs := run(t, home, "adopt", "c5d0", "dfc0"); code != 0 || !strings.HasPrefix(out, "moved 2 items from c5d0 to dfc0\n") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

func TestAdoptRefusals(t *testing.T) {
	home, st := adoptHome(t)
	for _, c := range []struct {
		session string
		args    []string
		want    string
	}{
		{"", []string{"adopt", "c5d0"}, "this is not a Claude Code session"},
		{"dfc08fd7", []string{"adopt", "dfc0"}, "same session"},
		{"c5d05701", []string{"adopt", "dfc0"}, "has not ended"},
		{"dfc08fd7", []string{"adopt", "nope"}, "nope"},
		{"dfc08fd7", []string{"adopt"}, "usage: sitrep adopt"},
		{"dfc08fd7", []string{"adopt", "c5d0", "dfc0", "inbox"}, "usage: sitrep adopt"},
		{"dfc08fd7", []string{"adopt", "c5d0", "--bogus"}, "usage: sitrep adopt"},
		{"dfc08fd7", []string{"adopt", "inbox"}, "inbox"},
	} {
		if code, out, errs := runAs(t, home, c.session, c.args...); code != 1 || out != "" || !strings.Contains(errs, c.want) {
			t.Errorf("%v: %d %q %q", c.args, code, out, errs)
		}
	}
	if st.Alias("c5d05701") != "deck" {
		t.Error("a refusal moved the name")
	}
}

func TestAdoptMerge(t *testing.T) {
	home, st := adoptHome(t)
	run(t, home, "add", "dfc0", "mine")
	run(t, home, "alias", "dfc0", "fresh")
	code, _, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0")
	if code != 1 || !strings.Contains(errs, "dfc0 already has 1 queued items, the name 'fresh'") || !strings.Contains(errs, "--merge") {
		t.Fatalf("%d %q", code, errs)
	}
	if b, _ := os.ReadFile(st.Path("c5d05701", "queue")); string(b) != "one\ntwo\n" {
		t.Errorf("a refusal changed the queue: %q", b)
	}
	code, out, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0", "--merge")
	want := "moved 2 items from c5d0 to dfc0\nkept the name 'deck' on c5d0, as dfc0 has its own\nmoved the pinned Objective from c5d0 to dfc0\n"
	if code != 0 || out != want {
		t.Fatalf("merge: %d %q %q", code, out, errs)
	}
	if b, _ := os.ReadFile(st.Path("dfc08fd7", "queue")); string(b) != "mine\none\ntwo\n" {
		t.Errorf("queue %q", b)
	}
}

func TestAdoptIsInTheHelpAndTheCompletion(t *testing.T) {
	if !strings.Contains(helpAll, "adopt <from>") || help["adopt"] == "" {
		t.Error("no help for adopt")
	}
	e := completionEnv(t)
	if got := e.complete(t.Context(), []string{"adopt", "--"}); !contains(got, "--merge") || !contains(got, "--dry-run") {
		t.Errorf("flags: %v", got)
	}
}

func TestAdoptFailureAfterTheItemsDoesNotSayTheNameMoved(t *testing.T) {
	home, st := adoptHome(t)
	if err := os.Mkdir(st.Path("dfc08fd7", "pinned"), 0o700); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0")
	if code != 1 || out != "moved 2 items from c5d0 to dfc0\n" || errs == "" {
		t.Errorf("%d %q %q", code, out, errs)
	}
	if st.Alias("c5d05701") != "deck" {
		t.Error("the name moved")
	}
}

func TestAdoptFromTheOldIdOfAResumedConversation(t *testing.T) {
	home, st := adoptHome(t)
	st.WriteFile(st.Path("c5d05701", "state"), []byte("working\n")) // its terminal is still open
	if code, _, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0"); code != 1 || !strings.Contains(errs, "has not ended") {
		t.Fatalf("a running session with no link: %d %q", code, errs)
	}
	dir := home + "/.claude/projects/-p"
	os.MkdirAll(dir, 0o700)
	os.WriteFile(dir+"/c5d05701.jsonl", []byte(`{"type":"continued-in","continuedInSessionId":"dfc08fd7"}`+"\n"), 0o600)
	if code, out, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0"); code != 0 || !strings.HasPrefix(out, "moved 2 items from c5d0 to dfc0\n") {
		t.Errorf("the conversation went on as dfc0: %d %q %q", code, out, errs)
	}
}

func TestAdoptTakesTheLinkOfABranchThatHasNothingElse(t *testing.T) {
	home := t.TempDir()
	st := state.Open(home)
	for _, id := range []string{"c5d05701", "dfc08fd7", "aaaa0001"} {
		st.WriteFile(st.Path(state.ID(id), "notes"), []byte("Objective: x\n"))
	}
	st.WriteFile(st.Path("c5d05701", "state"), []byte("ended\n"))
	st.SetParent("c5d05701", "aaaa0001")
	if code, out, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0", "--dry-run"); code != 0 || out != "would move the link to the parent aaaa from c5d0 to dfc0\n" || st.Parent("dfc08fd7") != "" {
		t.Fatalf("dry run: %d %q %q", code, out, errs)
	}
	if code, out, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0"); code != 0 || out != "moved the link to the parent aaaa from c5d0 to dfc0\n" || st.Parent("dfc08fd7") != "aaaa0001" {
		t.Fatalf("adopt: %d %q %q", code, out, errs)
	}
	if code, _, errs := runAs(t, home, "dfc08fd7", "adopt", "c5d0"); code != 1 || errs != "sitrep: nothing to adopt\n" {
		t.Errorf("again: %d %q", code, errs)
	}
}
