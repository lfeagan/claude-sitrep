package cli

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/clock"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

const kidID = "cf7ed3b6-0000-4000-8000-000000000003"

// reportHome has the session mom (from branchHome) and a Branch of it, kid.
func reportHome(t *testing.T) (string, state.Store) {
	t.Helper()
	home, _, st := branchHome(t)
	st.WriteFile(st.Path(kidID, "notes"), []byte("Objective: x\n"))
	st.SetParent(kidID, momID)
	return home, st
}

// report runs `sitrep report` as the session `as`, with stdin.
func report(t *testing.T, home, as, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	e := Env{Home: home, Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errb, Clock: clock.Real{}, Getenv: func(k string) string {
		if k == "CLAUDE_CODE_SESSION_ID" {
			return as
		}
		return ""
	}}
	code := Run(append([]string{"report"}, args...), e)
	return code, out.String(), errb.String()
}

func TestReportSavesItAndQueuesOneItemOnTheParent(t *testing.T) {
	home, st := reportHome(t)
	body := "The hook is slow because of \x1b[31mthe summarizer.\nDetails:\n\t- it spawns claude\n"
	code, out, errs := report(t, home, kidID, body, "--send")
	if code != 0 || out != "saved the report of cf7e and queued it on mom (now 1)\n" {
		t.Fatalf("send: %d %q %q", code, out, errs)
	}
	if got := (queue.Queue{Store: st}).Texts(momID); len(got) != 1 || got[0] != "Report from branch cf7e: The hook is slow because of [31mthe summarizer.; read it with sitrep report cf7ed3b6" {
		t.Errorf("queue %q", got)
	}
	if fi, err := os.Stat(st.Path(kidID, "report")); err != nil || fi.Mode().Perm() != state.FileMode {
		t.Errorf("report file: %v %v", err, fi)
	}
	if code, out, _ := run(t, home, "report", "cf7ed3b6"); code != 0 || out != "The hook is slow because of [31mthe summarizer.\nDetails:\n\t- it spawns claude\n" {
		t.Errorf("print: %d %q", code, out)
	}
	// sent again: the Report is replaced, and the item is not added twice
	if code, out, _ := report(t, home, kidID, "Better: it is the debounce.", "--send", "cf7e"); code != 0 || out != "saved the report of cf7e and updated its item on mom\n" {
		t.Errorf("again: %d %q", code, out)
	}
	if got := (queue.Queue{Store: st}).Texts(momID); len(got) != 1 || got[0] != "Report from branch cf7e: Better: it is the debounce.; read it with sitrep report cf7ed3b6" {
		t.Errorf("the item keeps its place and gets the new first line: %q", got)
	}
	if _, out, _ := run(t, home, "report", "cf7e"); out != "Better: it is the debounce.\n" {
		t.Errorf("replaced: %q", out)
	}
}

func TestReportItemKeepsTheCommandWhole(t *testing.T) {
	home, st := reportHome(t)
	if code, _, errs := report(t, home, kidID, strings.Repeat("long words ", 60), "--send"); code != 0 {
		t.Fatal(errs)
	}
	got := (queue.Queue{Store: st}).Texts(momID)[0]
	if !strings.HasSuffix(got, "…; read it with sitrep report cf7ed3b6") || len([]rune(got)) > queue.MaxItem {
		t.Errorf("item %q (%d)", got, len([]rune(got)))
	}
}

func TestReportGoesToTheParentAsItIsNowAfterAResume(t *testing.T) {
	home, st := reportHome(t)
	st.WriteFile(st.Path(newer, "notes"), []byte("Objective: x\n"))
	writeTranscript(t, home, momID, `{"type":"continued-in","continuedInSessionId":"`+newer+`"}`)
	if code, out, errs := report(t, home, kidID, "found it", "--send"); code != 0 || !strings.Contains(out, "queued it on dfc0") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

func TestReportRefusals(t *testing.T) {
	home, st := reportHome(t)
	for _, c := range []struct {
		as, stdin string
		args      []string
		want      string
	}{
		{"", "x", []string{"--send"}, "not a Claude Code session"},
		{momID, "x", []string{"--send"}, "mom is no branch"},
		{kidID, " \n\t\x1b\n", []string{"--send"}, "the report is empty"},
		{kidID, strings.Repeat("a", maxReport+1), []string{"--send"}, "at most 16 KB"},
		{kidID, "", []string{}, "usage: sitrep report"},
		{kidID, "", []string{"--send", "a", "b"}, "usage: sitrep report"},
		{kidID, "", []string{"--bogus"}, "usage: sitrep report"},
		{kidID, "", []string{"mom"}, "mom has no report"},
		{kidID, "", []string{"inbox"}, "inbox has no report"},
	} {
		if code, _, errs := report(t, home, c.as, c.stdin, c.args...); code != 1 || !strings.Contains(errs, c.want) {
			t.Errorf("%v as %q: %d %q", c.args, c.as, code, errs)
		}
	}
	if n := (queue.Queue{Store: st}).Count(momID); n != 0 {
		t.Errorf("a refusal queued %d", n)
	}
	// a report file that is a link is not printed
	os.Symlink("/etc/hosts", st.Path(kidID, "report"))
	if code, out, _ := run(t, home, "report", "cf7e"); code != 1 || out != "" {
		t.Errorf("a link: %d %q", code, out)
	}
	os.Remove(st.Path(kidID, "report"))
}

func TestTwoBranchesReportAtOnce(t *testing.T) {
	home, st := reportHome(t)
	const kid2 = "aaaa0000-0000-4000-8000-000000000004"
	st.WriteFile(st.Path(kid2, "notes"), []byte("Objective: x\n"))
	st.SetParent(kid2, momID)
	var wg sync.WaitGroup
	for _, id := range []string{kidID, kid2} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if code, _, errs := report(t, home, id, "found "+id, "--send"); code != 0 {
				t.Error(errs)
			}
		}()
	}
	wg.Wait()
	if n := (queue.Queue{Store: st}).Count(momID); n != 2 {
		t.Errorf("items %d", n)
	}
}

func TestAUsersItemThatNamesTheCommandIsNotTheReport(t *testing.T) {
	home, st := reportHome(t)
	q := queue.Queue{Store: st}
	q.Add(momID, textsafe.Clean("look at: sitrep report cf7ed3b6", 200))
	if code, out, _ := report(t, home, kidID, "found it", "--send"); code != 0 || !strings.Contains(out, "(now 2)") {
		t.Errorf("%d %q", code, out)
	}
}

func TestTheSameBranchReportingTwiceAtOnceLeavesOneItem(t *testing.T) {
	home, st := reportHome(t)
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			report(t, home, kidID, fmt.Sprintf("take %d", i), "--send")
		}()
	}
	wg.Wait()
	if n := (queue.Queue{Store: st}).Count(momID); n != 1 {
		t.Errorf("items %d", n)
	}
}

func TestAReportToAParentThatIsGoneWritesNothing(t *testing.T) {
	home, st := reportHome(t)
	os.Remove(st.Path(momID, "notes"))
	if code, _, errs := report(t, home, kidID, "found it", "--send"); code != 1 || !strings.Contains(errs, "is gone") {
		t.Errorf("%d %q", code, errs)
	}
	if state.IsRegular(st.Path(momID, "queue")) || state.IsRegular(st.Path(kidID, "report")) {
		t.Error("something was written")
	}
}

func TestReportReachesAParentThatWasClearedAndAdopted(t *testing.T) {
	home, st := reportHome(t)
	st.WriteFile(st.Path(newer, "notes"), []byte("Objective: x\n"))
	st.SetContinued(momID, newer)
	if code, out, errs := report(t, home, kidID, "found it", "--send"); code != 0 || !strings.Contains(out, "queued it on dfc0") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

func TestABranchThatGoesOnWithItsParentsConversationReportsNowhere(t *testing.T) {
	home, st := reportHome(t)
	st.SetContinued(momID, kidID) // kid adopted its parent after a /clear
	if code, _, errs := report(t, home, kidID, "found it", "--send"); code != 1 || !strings.Contains(errs, "no parent to report to") {
		t.Errorf("%d %q", code, errs)
	}
	if n := (queue.Queue{Store: st}).Count(kidID); n != 0 {
		t.Errorf("the Report went to its own queue: %d", n)
	}
}
