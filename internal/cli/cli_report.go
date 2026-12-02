package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// maxReport is the longest Report, in bytes.
const maxReport = 16 << 10

// cmdReport prints the Report of a Branch, or with --send saves one from standard input and queues an item on the parent that says where
// to read it (docs/BRANCH.md).
func cmdReport(e Env, args []string) error {
	const usage = "usage: sitrep report <id>\n       sitrep report --send [<id>] < report"
	send := len(args) > 0 && args[0] == "--send"
	if send {
		args = args[1:]
	}
	if len(args) > 1 || (!send && len(args) != 1) || (len(args) == 1 && strings.HasPrefix(args[0], "-")) {
		return usageError(usage)
	}
	if !send {
		return printReport(e, args[0])
	}
	who := e.Getenv("CLAUDE_CODE_SESSION_ID")
	if len(args) == 1 {
		who = args[0]
	}
	if who == "" {
		return errors.New("this is not a Claude Code session, so say which Branch reports: sitrep report --send <id>")
	}
	id, err := e.resolve(who)
	if err != nil {
		return err
	}
	st := e.store()
	parent := st.Parent(id)
	if parent == "" {
		return fmt.Errorf("%s is no branch: only a session started with sitrep branch has a parent to report to", e.label(id))
	}
	// a resume moves the parent's conversation to a new id, and the Report goes where it is now
	follow := e.nextFunc()
	for hop := 0; hop < 8; hop++ {
		next, ok := follow(string(parent))
		if !ok || !state.IsRegular(st.Path(state.ID(next), "notes")) {
			break
		}
		if state.ID(next) == id { // an adopt after a /clear made this Branch the successor of its own parent
			return fmt.Errorf("%s goes on with its parent's conversation, so it has no parent to report to", e.label(id))
		}
		parent = state.ID(next)
	}
	if !state.IsRegular(st.Path(parent, "notes")) { // a queue on a folder that no listing shows would be lost
		return fmt.Errorf("the parent of %s, %s, is gone, so there is no queue to report to", e.label(id), queue.Label(parent))
	}
	if e.Stdin == nil {
		return errors.New("the report is read from standard input")
	}
	b, err := io.ReadAll(io.LimitReader(e.Stdin, maxReport+1))
	if err != nil {
		return err
	}
	if len(b) > maxReport {
		return fmt.Errorf("a report is at most %d KB; make it shorter", maxReport>>10)
	}
	text := strings.TrimSpace(textsafe.Strip(string(b)).String())
	if text == "" {
		return errors.New("the report is empty")
	}
	if err := st.WriteFile(st.Path(id, "report"), []byte(text+"\n")); err != nil {
		return err
	}
	key := "sitrep report " + string(id[:min(len(id), 8)])
	// the item of this Branch is the one that starts as a Report and ends with its command; a user's own item that names the command is not
	same := func(it string) bool {
		return strings.HasPrefix(it, reportHead) && strings.HasSuffix(it, "; read it with "+key)
	}
	replaced, n, err := e.queue().Put(parent, reportItem(e.label(id), text, key), same)
	if err != nil {
		return err
	}
	if replaced {
		fmt.Fprintf(e.Stdout, "saved the report of %s and updated its item on %s\n", e.label(id), e.label(parent))
		return nil
	}
	fmt.Fprintf(e.Stdout, "saved the report of %s and queued it on %s (now %d)\n", e.label(id), e.label(parent), n)
	return nil
}

// reportHead starts the item a Report leaves on its parent's queue.
const reportHead = "Report from branch "

// reportItem is the item a Report leaves on the parent's queue: who reported, its first line, and the command that prints it, which is
// never cut.
func reportItem(label, text, key string) textsafe.Text {
	first, _, _ := strings.Cut(text, "\n")
	head, tail := reportHead+label+": ", "; read it with "+key
	room := queue.MaxTyped - utf8.RuneCountInString(head) - utf8.RuneCountInString(tail) // short, so that the command at its end is seen
	return textsafe.Clean(head+textsafe.CleanMarked(first, max(room, 2)).String()+tail, queue.MaxTyped)
}

func printReport(e Env, who string) error {
	id, err := e.resolve(who)
	if err != nil {
		return err
	}
	b, err := state.ReadFile(e.store().Path(id, "report"), maxReport+1)
	if err != nil {
		return fmt.Errorf("%s has no report", e.label(id))
	}
	fmt.Fprint(e.Stdout, textsafe.Strip(string(b)))
	return nil
}
