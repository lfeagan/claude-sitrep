package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// cmdResume resumes an ended session in this terminal, from the folder its conversation was started in (docs/RESUME.md).
func cmdResume(e Env, args []string) error {
	const usage = "usage: sitrep resume <id> [--print]"
	var words []string
	var print bool
	for _, a := range args {
		switch {
		case a == "--print":
			print = true
		case strings.HasPrefix(a, "-"):
			return usageError(usage)
		default:
			words = append(words, a)
		}
	}
	if len(words) != 1 {
		return usageError(usage)
	}
	if !print && (e.Interactive == nil || !e.Interactive()) {
		return errors.New("a resume takes over a terminal, and this is none; run 'sitrep resume --print' and paste the command into one")
	}
	// only Claude Code's own link: an adopt link leads to the conversation that a /clear started, which is not this one
	follow := func(id string) (string, bool) { return live.ContinuedIn(e.configDir(), id) }
	running := func(id state.ID) error {
		if e.lazyRegistry()().Has(string(id)) { // a second process would write the same transcript
			return fmt.Errorf("%s is running; it cannot be resumed twice", e.label(id))
		}
		return nil
	}
	id, dir, err := e.conversation(words[0], follow, "resume", "resumed", running)
	if err != nil {
		return err
	}
	claude := []string{"--resume", string(id)}
	if print {
		fmt.Fprintf(e.Stdout, "cd %s && claude --resume %s\n", shellQuote(dir), id)
		return nil
	}
	if e.FindClaude != nil && e.FindClaude() != nil {
		return errors.New("claude is not on the PATH of this terminal")
	}
	fmt.Fprintf(e.Stderr, "sitrep: resuming %s in %s\n", e.label(id), dir)
	if e.ExecClaude == nil {
		return errors.New("cannot start claude from here")
	}
	return e.ExecClaude(dir, claude)
}
