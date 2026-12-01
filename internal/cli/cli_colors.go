package cli

import (
	"errors"
	"strings"
	"time"

	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/tui"
)

// colorsFile is sitrep.conf, as the colour tool reads and writes it.
type colorsFile struct {
	c   conf.Conf
	now func() time.Time
}

func (f colorsFile) Path() string { return f.c.Target() }
func (f colorsFile) Values() (string, string) {
	theme, colors := f.c.FromFile("SITREP_THEME"), f.c.FromFile("SITREP_COLORS")
	if !conf.ValidTheme(strings.ToLower(theme)) {
		theme = ""
	}
	if !conf.ValidColors(colors) {
		colors = ""
	}
	return theme, colors
}
func (f colorsFile) Read() (string, error)              { return f.c.ReadBody() }
func (f colorsFile) Write(out, original string) error   { return f.c.WriteBody(out, original) }
func (f colorsFile) Backup(body string) (string, error) { return f.c.Backup(body, f.now()) }

// cmdColors is the colour tool: a preview of every use of colour, and a picker for each setting.
func cmdColors(e Env, args []string) error {
	fs := e.flags("colors")
	light := fs.Bool("light", false, "preview a light terminal, without asking the terminal which it is")
	dark := fs.Bool("dark", false, "preview a dark terminal, without asking the terminal which it is")
	readOnly := fs.Bool("read-only", envOn(e.conf().Get, "SITREP_TUI_READONLY"), "do not write sitrep.conf (or set SITREP_TUI_READONLY)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	e.chooseLanguage()
	if *light && *dark {
		return usageError("usage: sitrep colors [--light|--dark] [--read-only]")
	}
	if !e.isTerminal() {
		return errors.New("sitrep colors needs a terminal")
	}
	opts := tui.ColorsOptions{Sessions: demoSnapshot(e.Clock.Now().Unix()), File: colorsFile{e.conf(), e.Clock.Now}, ReadOnly: *readOnly}
	switch {
	case *light:
		f := false
		opts.Dark = &f
	case *dark:
		t := true
		opts.Dark = &t
	}
	opts.Notes = e.colorNotes()
	return tui.RunColors(opts)
}

// colorNotes are what the colour tool says when it opens: a setting that the environment overrides, a value in the file that the dashboard
// ignores, NO_COLOR.
func (e Env) colorNotes() []string {
	var notes []string
	for _, n := range conf.Editable {
		if e.Getenv(n) != "" {
			notes = append(notes, n+" is set in the environment, which beats sitrep.conf: a change here shows only where it is unset.")
		}
	}
	if f := e.conf(); !conf.ValidColors(f.FromFile("SITREP_COLORS")) || !conf.ValidTheme(strings.ToLower(f.FromFile("SITREP_THEME"))) {
		notes = append(notes, "sitrep.conf has a theme or colours the dashboard ignores (too long, or a character it does not read): they are not shown here.")
	}
	if e.Getenv("NO_COLOR") != "" {
		notes = append(notes, "NO_COLOR is set: the terminal may show no colour.")
	}
	return notes
}
