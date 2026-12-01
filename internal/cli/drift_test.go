package cli

import (
	"bytes"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/lfeagan/claude-sitrep/internal/clock"
)

// A command is in the map of commands, in the completion specs and in the help. These tests fail when one of them is changed without the others.

func TestEveryCommandHasACompletionSpecAndEverySpecIsACommand(t *testing.T) {
	for _, name := range commandNames() {
		if _, ok := specs[name]; !ok {
			t.Errorf("%s is a command and has no entry in specs (completion.go)", name)
		}
	}
	for name := range specs {
		if _, ok := commands[name]; !ok {
			t.Errorf("%s has a spec and is not a command", name)
		}
	}
}

func TestEveryCommandHasHelp(t *testing.T) {
	for _, name := range commandNames() {
		if name == "help" {
			continue
		}
		if help[name] == "" {
			t.Errorf("sitrep help %s has nothing to say", name)
		}
	}
}

// The flags that a command declares with the flag package are the flags that completion offers.
func TestTheFlagsACommandDeclaresAreTheFlagsCompletionOffers(t *testing.T) {
	for _, name := range []string{"dash", "status", "colors", "log"} {
		var out, errb bytes.Buffer
		e := Env{Home: t.TempDir(), Getenv: func(string) string { return "" }, Stdout: &out, Stderr: &errb, Clock: clock.Real{}}
		Run([]string{name, "--no-such-flag"}, e) // the flag package then prints the flags it knows
		var declared []string
		for _, l := range strings.Split(errb.String(), "\n") {
			if f, ok := strings.CutPrefix(l, "  -"); ok {
				f = strings.Fields(f)[0]
				if len(f) == 1 {
					declared = append(declared, "-"+f)
				} else {
					declared = append(declared, "--"+f)
				}
			}
		}
		if len(declared) == 0 {
			t.Fatalf("%s printed no flags: %q", name, errb.String())
		}
		want := append([]string(nil), specs[name].flags...)
		sort.Strings(declared)
		sort.Strings(want)
		if strings.Join(declared, " ") != strings.Join(want, " ") {
			t.Errorf("sitrep %s declares %v, and completion offers %v", name, declared, want)
		}
	}
}

// A flag that the help of a command names is a flag that completion offers. The words that are not flags of the command are left out here.
func TestTheFlagsTheHelpNamesAreFlagsCompletionOffers(t *testing.T) {
	other := map[string]map[string]bool{ // flags named in a help that belong to another program or another command
		"log":        {"-r": true},     // jq -r, in an example
		"help":       {"--help": true}, // the flag of every command
		"completion": {"--tab": true},  // the flag of dash, in a sentence about what is completed
	}
	re := regexp.MustCompile(`(^|[\s(\[|])(--?[a-z][a-z-]*)`)
	for name, text := range help {
		sp, ok := specs[name]
		if !ok {
			continue
		}
		have := map[string]bool{}
		for _, f := range sp.flags {
			have[f] = true
		}
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			f := m[2]
			if have[f] || other[name][f] {
				continue
			}
			t.Errorf("the help of %s names %s, which is not in its completion spec %v", name, f, sp.flags)
		}
	}
}

func TestIsYes(t *testing.T) {
	for in, want := range map[string]bool{"y": true, "Y": true, "yes": true, "YES": true, " Yes\n": true, "": false, "n": false, "no": false, "yep": false, "y y": false} {
		if got := isYes(in); got != want {
			t.Errorf("isYes(%q) = %v", in, got)
		}
	}
}
