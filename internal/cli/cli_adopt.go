package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/live"
	"github.com/lfeagan/claude-sitrep/internal/queue"
	"github.com/lfeagan/claude-sitrep/internal/state"
)

// cmdAdopt gives a session the items, the name and the pinned Objective of one that has ended, as a new session of the same work needs them
// after /clear.
func cmdAdopt(e Env, args []string) error {
	const usage = "usage: sitrep adopt <from> [<to>] [--merge] [--dry-run]"
	var ids []string
	var merge, dry bool
	for _, a := range args {
		switch a {
		case "--merge":
			merge = true
		case "--dry-run":
			dry = true
		default:
			if strings.HasPrefix(a, "-") {
				return usageError(usage)
			}
			ids = append(ids, a)
		}
	}
	if len(ids) < 1 || len(ids) > 2 {
		return usageError(usage)
	}
	if len(ids) == 1 {
		cur := e.Getenv("CLAUDE_CODE_SESSION_ID")
		if cur == "" {
			return errors.New("this is not a Claude Code session, so say which session adopts: sitrep adopt <from> <to>")
		}
		ids = append(ids, cur)
	}
	from, err := e.resolve(ids[0])
	if err != nil {
		return err
	}
	to, err := e.resolve(ids[1])
	if err != nil {
		return err
	}
	if from == to {
		return errors.New("from and to are the same session")
	}
	// a resume can move the conversation to a new id while the terminal of the old one stays open: the old one is over for adopting
	ended := e.endedFunc()
	gone := func(id state.ID) bool { return ended(id) || live.Continues(e.configDir(), string(id), string(to)) }
	r, err := e.queue().Adopt(from, to, merge, dry, gone)
	if err != nil && len(r.Items) == 0 && r.Name == "" && r.Pin.String() == "" && r.Parent == "" {
		return err
	}
	verb, kept := "moved", "kept"
	if dry {
		verb, kept = "would move", "would keep"
	}
	f, t := queue.Label(from), queue.Label(to)
	if n := len(r.Items); n > 0 {
		fmt.Fprintf(e.Stdout, "%s %s from %s to %s\n", verb, plural(n, "item", "items"), f, t)
	}
	if r.Name != "" {
		fmt.Fprintf(e.Stdout, "%s the name '%s' from %s to %s\n", verb, r.Name, f, t)
	}
	if r.NameKept != "" {
		fmt.Fprintf(e.Stdout, "%s the name '%s' on %s, as %s has its own\n", kept, r.NameKept, f, t)
	}
	if r.Pin.String() != "" {
		fmt.Fprintf(e.Stdout, "%s the pinned Objective from %s to %s\n", verb, f, t)
	}
	if r.Parent != "" {
		fmt.Fprintf(e.Stdout, "%s the link to the parent %s from %s to %s\n", verb, queue.Label(r.Parent), f, t)
	}
	if r.ParentKept != "" {
		fmt.Fprintf(e.Stdout, "%s the link to the parent %s on %s, as %s has its own or is above it\n", kept, queue.Label(r.ParentKept), f, t)
	}
	if r.PinKept {
		fmt.Fprintf(e.Stdout, "%s the pinned Objective on %s, as %s has its own\n", kept, f, t)
	}
	return err
}
