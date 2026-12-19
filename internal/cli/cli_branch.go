package cli

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
	"github.com/lfeagan/claude-sitrep/internal/transcript"
)

// branchRecordAge is how long a pending record waits for its Branch to start.
const branchRecordAge = 24 * time.Hour

// cmdBranch starts a Branch of a session: a fork of its conversation under a new id, in this terminal (docs/BRANCH.md).
func cmdBranch(e Env, args []string) error {
	const usage = "usage: sitrep branch <id> [topic | --topic-hex <hex>] [--plan] [--print]"
	var words []string
	var plan, print bool
	hexTopic, hexSeen := "", false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--plan":
			plan = true
		case "--print":
			print = true
		case "--topic-hex": // the dashboard's form of a topic: only 0-9 and a-f reach the shell that a new tab types it into
			if i+1 >= len(args) || hexSeen {
				return usageError(usage)
			}
			i++
			hexTopic, hexSeen = args[i], true
		default:
			if strings.HasPrefix(a, "--") || strings.HasPrefix(a, "-") && len(words) < 1 { // a topic may hold "-x", never an unknown flag

				return usageError(usage)
			}
			words = append(words, a)
		}
	}
	if len(words) < 1 {
		return usageError(usage)
	}
	topicText := strings.Join(words[1:], " ")
	if hexSeen { // checked before anything else, so that a flag taken as its value is refused whatever follows
		b, err := hex.DecodeString(hexTopic)
		if err != nil || hexTopic == "" || len(words) > 1 || !utf8.Valid(b) {
			return usageError(usage)
		}
		topicText = string(b)
	}
	if !print && (e.Interactive == nil || !e.Interactive()) {
		return errors.New("a branch takes over a terminal, and this is none; run 'sitrep branch --print' and paste the command into one")
	}
	parent, dir, err := e.conversation(words[0], e.nextFunc(), "branch", "branched", nil)
	if err != nil {
		return err
	}
	topic := textsafe.Clean(topicText, state.MaxTopic).String()
	branch, err := newSessionID()
	if err != nil {
		return err
	}
	claude := []string{"--resume", string(parent), "--fork-session", "--session-id", string(branch)}
	if strings.TrimSpace(topic) != "" {
		claude = append(claude, "--name="+topic) // one word, so that a topic that starts with - is never read as a flag
	}
	if plan {
		claude = append(claude, "--permission-mode", "plan")
	}
	if !print && e.FindClaude != nil {
		if err := e.FindClaude(); err != nil { // before the record, so that a terminal without claude leaves none
			return errors.New("claude is not on the PATH of this terminal")
		}
	}
	st := e.store()
	if e.Clock != nil {
		st.PruneBranches(e.Clock.Now(), branchRecordAge)
	}
	if err := st.WriteBranch(branch, parent, topic); err != nil {
		return fmt.Errorf("cannot record the branch: %w", err)
	}
	if print {
		q := make([]string, len(claude))
		for i, a := range claude {
			q[i] = shellQuote(a)
		}
		fmt.Fprintf(e.Stdout, "cd %s && claude %s\n", shellQuote(dir), strings.Join(q, " "))
		return nil
	}
	fmt.Fprintf(e.Stderr, "sitrep: a branch of %s, as %s\n", e.label(parent), branch[:4])
	if e.ExecClaude == nil {
		return errors.New("cannot start claude from here")
	}
	return e.ExecClaude(dir, claude)
}

// conversation finds the session that <word> names, followed to its newest id, and the folder its transcript was started in, which is
// where claude must run to find it. verb and done ("branch", "branched") are for the refusals; check, when set, refuses the id it reached
// before the folder is looked at.
func (e Env) conversation(word string, follow func(id string) (string, bool), verb, done string, check func(state.ID) error) (state.ID, string, error) {
	id, err := e.resolve(word)
	if err != nil {
		return "", "", err
	}
	if id == state.Inbox {
		return "", "", fmt.Errorf("the inbox is no session to %s", verb)
	}
	// a resume moves the conversation to a new id, and the newest one is the conversation
	for hop := 0; hop < 8; hop++ {
		next, ok := follow(string(id))
		if !ok {
			break
		}
		id = state.ID(next)
	}
	if !state.IsRegular(e.store().Path(id, "notes")) { // a session the hook has not seen yet has no conversation to go on with
		return "", "", fmt.Errorf("sitrep has not seen %s yet; it can be %s after its first prompt", e.label(id), done)
	}
	if check != nil {
		if err := check(id); err != nil {
			return "", "", err
		}
	}
	tp := transcript.Find(e.configDir(), string(id))
	if tp == "" {
		return "", "", fmt.Errorf("%s has no transcript", e.label(id))
	}
	dir := transcript.Cwd(tp)
	if fi, err := os.Stat(dir); dir == "" || !filepath.IsAbs(dir) || err != nil || !fi.IsDir() {
		return "", "", fmt.Errorf("the folder of %s is gone: '%s'", e.label(id), textsafe.Clean(dir, 300))
	}
	if textsafe.Sane(dir, 0).String() != dir { // printed by --print, it would reach the terminal as other bytes (invariant 1)
		return "", "", fmt.Errorf("the folder of %s has a character in its name that a terminal would misread: '%s'", e.label(id), textsafe.Clean(dir, 300))
	}
	return id, dir, nil
}

// newSessionID is a random UUID (version 4), the form Claude Code requires of --session-id.
func newSessionID() (state.ID, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return state.ParseID(fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]))
}

// plainWord is a word that bash and zsh read back as it is. zsh expands a word that starts with = into the path of a command.
var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./-][A-Za-z0-9_./:=@%+,-]*$`)

// shellQuote makes a word that a POSIX shell, or zsh, reads back as it is, so that a topic with $(…) or ; runs nothing when pasted.
func shellQuote(s string) string {
	if plainWord.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
