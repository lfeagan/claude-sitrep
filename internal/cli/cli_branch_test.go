package cli

import (
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/runner"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

const (
	momID = "c5d05701-0000-4000-8000-000000000001"
	newer = "dfc08fd7-0000-4000-8000-000000000002"
)

// branchHome has a session mom, named mom, with a transcript that names work as its folder.
func branchHome(t *testing.T) (home, work string, st state.Store) {
	t.Helper()
	home, work = t.TempDir(), t.TempDir()
	st = state.Open(home)
	if err := st.WriteFile(st.Path(momID, "notes"), []byte("Objective: x\n")); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(t, home, "alias", "c5d0", "mom"); code != 0 {
		t.Fatal(errs)
	}
	writeTranscript(t, home, momID, `{"type":"user","cwd":"`+work+`","message":{"content":"hi"}}`)
	return home, work, st
}

func writeTranscript(t *testing.T, home, id string, lines ...string) {
	t.Helper()
	dir := filepath.Join(home, ".claude", "projects", "p")
	os.MkdirAll(dir, 0o700)
	if err := os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

type execCall struct {
	dir  string
	args []string
}

// branchEnv is an Env with a terminal, whose exec records what it was asked to run.
func branchEnv(home string, calls *[]execCall) Env {
	return Env{Home: home, Runner: runner.Exec{}, Interactive: func() bool { return true }, ExecClaude: func(dir string, args []string) error {
		*calls = append(*calls, execCall{dir, args})
		return nil
	}}
}

var uuidRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestBranchForksTheParentInItsFolderAndRecordsIt(t *testing.T) {
	home, work, st := branchHome(t)
	var calls []execCall
	code, _, errs := runEnv(t, branchEnv(home, &calls), "branch", "mom", "why", "is", "x", "slow", "--plan")
	if code != 0 || len(calls) != 1 {
		t.Fatalf("branch: %d %q %v", code, errs, calls)
	}
	c := calls[0]
	if c.dir != work {
		t.Errorf("dir %q, want %q", c.dir, work)
	}
	want := []string{"--resume", momID, "--fork-session", "--session-id", c.args[4], "--name=why is x slow", "--permission-mode", "plan"}
	if strings.Join(c.args, "|") != strings.Join(want, "|") || !uuidRe.MatchString(c.args[4]) {
		t.Errorf("args %q", c.args)
	}
	if !strings.Contains(errs, "a branch of mom, as "+c.args[4][:4]) {
		t.Errorf("stderr %q", errs)
	}
	parent, topic, ok := st.TakeBranch(state.ID(c.args[4]))
	if !ok || parent != momID || topic != "why is x slow" {
		t.Errorf("record %q %q %v", parent, topic, ok)
	}
}

func TestBranchWithoutATopicGivesNoName(t *testing.T) {
	home, _, _ := branchHome(t)
	var calls []execCall
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "branch", "c5d0"); code != 0 || len(calls) != 1 || len(calls[0].args) != 5 {
		t.Fatalf("branch: %d %q %v", code, errs, calls)
	}
}

func TestBranchForksTheNewestIdOfAResumedParent(t *testing.T) {
	home, _, st := branchHome(t)
	st.WriteFile(st.Path(newer, "notes"), []byte("Objective: x\n"))
	work := t.TempDir()
	writeTranscript(t, home, momID, `{"type":"user","cwd":"/old","message":{"content":"hi"}}`, `{"type":"continued-in","continuedInSessionId":"`+newer+`"}`)
	writeTranscript(t, home, newer, `{"type":"user","cwd":"`+work+`","message":{"content":"hi"}}`)
	var calls []execCall
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "branch", "mom"); code != 0 || len(calls) != 1 || calls[0].args[1] != newer || calls[0].dir != work {
		t.Fatalf("branch: %d %q %v", code, errs, calls)
	}
}

func TestBranchRefusals(t *testing.T) {
	home, work, st := branchHome(t)
	st.WriteFile(st.Path("nohist", "notes"), []byte("Objective: x\n"))
	st.WriteFile(st.Path("gone0000", "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, "gone0000", `{"type":"user","cwd":"`+filepath.Join(work, "missing")+`"}`)
	odd := filepath.Join(work, "a\x1b[2Jb")
	if err := os.Mkdir(odd, 0o700); err != nil {
		t.Fatal(err)
	}
	st.WriteFile(st.Path("odd00000", "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, "odd00000", `{"type":"user","cwd":"`+strings.ReplaceAll(odd, "\x1b", `\u001b`)+`"}`)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"branch"}, "usage: sitrep branch"},
		{[]string{"branch", "--bogus", "mom"}, "usage: sitrep branch"},
		{[]string{"branch", "mom", "topic", "--plann"}, "usage: sitrep branch"},
		{[]string{"branch", "inbox"}, "inbox is no session"},
		{[]string{"branch", "nope"}, "nope"},
		{[]string{"branch", "nohist"}, "no transcript"},
		{[]string{"branch", "gone"}, "folder of gone is gone"},
		{[]string{"branch", "odd"}, "a terminal would misread"},
		{[]string{"branch", "odd", "--print"}, "a terminal would misread"},
	} {
		var calls []execCall
		code, _, errs := runEnv(t, branchEnv(home, &calls), c.args...)
		if code == 0 || !strings.Contains(errs, c.want) || len(calls) != 0 || strings.Contains(errs, "\x1b") {
			t.Errorf("%v: %d %q %v", c.args, code, errs, calls)
		}
	}
	if entries, _ := os.ReadDir(st.BranchesDir()); len(entries) != 0 {
		t.Errorf("a refusal left a record: %v", entries)
	}
	// no terminal: refused, nothing recorded, and it points to --print
	if code, _, errs := run(t, home, "branch", "mom"); code != 1 || !strings.Contains(errs, "--print") {
		t.Errorf("without a terminal: %d %q", code, errs)
	}
	if entries, _ := os.ReadDir(st.BranchesDir()); len(entries) != 0 {
		t.Errorf("no terminal left a record: %v", entries)
	}
}

func TestBranchPrintQuotesWhatAShellWouldRun(t *testing.T) {
	home, work, st := branchHome(t)
	code, out, errs := run(t, home, "branch", "mom", "$(touch", "pwned);", "it's", "--print")
	if code != 0 {
		t.Fatalf("%d %q", code, errs)
	}
	m := regexp.MustCompile(`--session-id (\S+)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("out %q", out)
	}
	want := "cd " + work + " && claude --resume " + momID + " --fork-session --session-id " + m[1] + ` '--name=$(touch pwned); it'\''s'` + "\n"
	if out != want {
		t.Errorf("out\n%q\nwant\n%q", out, want)
	}
	if _, _, ok := st.TakeBranch(state.ID(m[1])); !ok {
		t.Error("--print records the Branch")
	}
	// the printed words are the words: a shell reads them back unchanged and runs nothing
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	dir := t.TempDir()
	got, err := exec.Command(sh, "-c", `cd "$1" && printf '%s\n' `+out[strings.Index(out, "'--name="):], "sh", dir).Output()
	if err != nil || string(got) != "--name=$(touch pwned); it's\n" {
		t.Errorf("sh read %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pwned")); err == nil {
		t.Error("the topic ran")
	}
}

func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{"plain-word_1.2": "plain-word_1.2", "two words": "'two words'", "it's": `'it'\''s'`, "": "''", "/a b/c": "'/a b/c'", "=ls": "'=ls'", "a=b": "a=b"} {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBranchRefusesAResumeThatSitrepHasNotSeen(t *testing.T) {
	home, work, st := branchHome(t)
	writeTranscript(t, home, momID, `{"type":"user","cwd":"`+work+`"}`, `{"type":"continued-in","continuedInSessionId":"`+newer+`"}`)
	writeTranscript(t, home, newer, `{"type":"user","cwd":"`+work+`"}`)
	var calls []execCall
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "branch", "mom"); code != 1 || !strings.Contains(errs, "has not seen dfc0") || len(calls) != 0 {
		t.Errorf("%d %q %v", code, errs, calls)
	}
	if entries, _ := os.ReadDir(st.BranchesDir()); len(entries) != 0 {
		t.Errorf("a refusal left a record: %v", entries)
	}
}

func TestBranchWithoutClaudeWritesNoRecord(t *testing.T) {
	home, _, st := branchHome(t)
	var calls []execCall
	e := branchEnv(home, &calls)
	e.FindClaude = func() error { return errors.New("not found") }
	if code, _, errs := runEnv(t, e, "branch", "mom"); code != 1 || !strings.Contains(errs, "claude is not on the PATH") || len(calls) != 0 {
		t.Errorf("%d %q %v", code, errs, calls)
	}
	if entries, _ := os.ReadDir(st.BranchesDir()); len(entries) != 0 {
		t.Errorf("a record was left: %v", entries)
	}
}

func TestBranchTakesATopicAsHex(t *testing.T) {
	home, _, st := branchHome(t)
	var calls []execCall
	topic := "why $(x) is slow"
	if code, _, errs := runEnv(t, branchEnv(home, &calls), "branch", "mom", "--topic-hex", hex.EncodeToString([]byte(topic))); code != 0 || len(calls) != 1 {
		t.Fatalf("%d %q", code, errs)
	}
	if args := calls[0].args; args[5] != "--name="+topic {
		t.Errorf("args %q", args)
	}
	if _, got, ok := st.TakeBranch(state.ID(calls[0].args[4])); !ok || got != topic {
		t.Errorf("record topic %q", got)
	}
	for _, bad := range [][]string{
		{"branch", "mom", "--topic-hex", "zz"},
		{"branch", "mom", "--topic-hex", "--print"}, // the flag is taken as the value, and refused as hex before anything runs
		{"branch", "mom", "--topic-hex", "ff"},      // not UTF-8
		{"branch", "mom", "words", "--topic-hex", "6869"},
		{"branch", "mom", "--topic-hex"},
		{"branch", "mom", "--topic-hex", "6869", "--topic-hex", "6869"},
		{"branch", "mom", "--topic-hex", "", "--topic-hex", "6869"},
	} {
		if code, _, errs := runEnv(t, branchEnv(home, &calls), bad...); code == 0 || !strings.Contains(errs, "usage") {
			t.Errorf("%v: %d %q", bad, code, errs)
		}
	}
}

func TestABranchTopicThatLooksLikeAFlagStaysTheName(t *testing.T) {
	home, _, _ := branchHome(t)
	var calls []execCall
	for _, args := range [][]string{
		{"branch", "mom", "--topic-hex", hex.EncodeToString([]byte("--dangerously-skip-permissions"))},
		{"branch", "mom", "-n", "-p"},
	} {
		calls = calls[:0]
		if code, _, errs := runEnv(t, branchEnv(home, &calls), args...); code != 0 || len(calls) != 1 {
			t.Fatalf("%q: %d %q", args, code, errs)
		}
		for _, a := range calls[0].args[5:] {
			if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--name=") && a != "--permission-mode" {
				t.Errorf("%q: the topic reached claude as a word of its own: %q", args, calls[0].args)
			}
		}
	}
}
