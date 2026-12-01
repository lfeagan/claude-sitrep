package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/conf"
	"github.com/lfeagan/claude-sitrep/internal/setting"
)

const configUsage = "usage: sitrep config [list] [--json] | get <name> | set <name> <value> [--dry-run] | unset <name> [--dry-run]"

// cmdConfig lists the settings of sitrep.conf, and changes one line of it at a time. A value is checked by internal/setting before anything is
// written, and the write is the color tool's: the bytes read are saved first, and the file is replaced only if it still holds them.
func cmdConfig(e Env, args []string) error {
	// Flags may come anywhere, since the flag package would stop at the first argument.
	var pos []string
	var dry, asJSON bool
	for _, a := range args {
		switch a {
		case "--dry-run":
			dry = true
		case "--json":
			asJSON = true
		default:
			if strings.HasPrefix(a, "-") && !(len(a) > 1 && a[1] >= '0' && a[1] <= '9') { // -1 is a value, which the check refuses with its range
				return usageError(configUsage)
			}
			pos = append(pos, a)
		}
	}
	sub := "list"
	if len(pos) > 0 {
		sub, pos = pos[0], pos[1:]
	}
	switch {
	case sub == "list" && len(pos) == 0 && !dry:
		return e.configList(asJSON)
	case sub == "get" && len(pos) == 1 && !dry && !asJSON:
		return e.configGet(pos[0])
	case sub == "set" && len(pos) == 2 && !asJSON:
		return e.configSet(pos[0], pos[1], dry)
	case sub == "unset" && len(pos) == 1 && !asJSON:
		return e.configUnset(pos[0], dry)
	}
	return usageError(configUsage)
}

// configRow is a setting as `config list --json` and `get` know it.
type configRow struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Source  string `json:"source"` // default, file or environment
	Default string `json:"default"`
	Kind    string `json:"kind"`
	File    string `json:"file,omitempty"` // what sitrep.conf holds, when it holds a line
}

var kindNames = map[setting.Kind]string{setting.Switch: "switch", setting.Int: "number", setting.List: "list", setting.Duration: "duration", setting.Style: "style", setting.Language: "language", setting.Tag: "tag", setting.Owned: "owned"}

// shown is a value for a person: nothing is "(none)".
func shown(v string) string {
	if v == "" {
		return "(none)"
	}
	return v
}

func (e Env) configRow(s setting.Setting) configRow {
	c := e.conf()
	r := configRow{Name: s.Name, Value: s.Read(c), Source: "default", Default: s.Default, Kind: kindNames[s.Kind], File: c.FromFile(s.Name)}
	switch {
	case e.Getenv(s.Name) != "":
		r.Source = "environment"
	case r.File != "":
		r.Source = "file"
	}
	return r
}

// configList prints the settings in alphabetical order of their names.
func (e Env) configList(asJSON bool) error {
	if err := e.store().Check(); err != nil {
		return err
	}
	all := append([]setting.Setting(nil), setting.Settings...)
	sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
	rows := make([]configRow, 0, len(all))
	w, vw := 0, 0
	for _, s := range all {
		r := e.configRow(s)
		rows = append(rows, r)
		w, vw = max(w, len(s.Name)), max(vw, len(shown(r.Value)))
	}
	if asJSON {
		b, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(e.Stdout, string(b))
		return nil
	}
	for i, r := range rows {
		fmt.Fprintf(e.Stdout, "%-*s  %-*s  %-11s %s\n", w, r.Name, vw, shown(r.Value), r.Source, all[i].Help())
	}
	return nil
}

func (e Env) findSetting(name string) (setting.Setting, error) {
	s, ok := setting.Find(name)
	if ok {
		return s, nil
	}
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "SITREP_HUD_CMD", "HUD_CMD":
		return setting.Setting{}, errors.New("SITREP_HUD_CMD holds the status line command, and sitrep setup writes it")
	case "SITREP_STATE_DIR", "STATE_DIR":
		return setting.Setting{}, errors.New("SITREP_STATE_DIR is read from the environment only, since sitrep.conf is inside the folder it names")
	}
	msg := fmt.Sprintf("no setting named %q", name)
	if near := setting.Suggest(name); len(near) > 0 {
		msg += "; did you mean " + strings.Join(near, ", ") + "?"
	} else {
		msg += "; sitrep config lists them"
	}
	return setting.Setting{}, errors.New(msg)
}

// notRead says whether the program would read raw other than as it is written: a switch by the words it knows, and any other kind by the
// form that set writes, since its reader falls back to the default for anything else.
func notRead(s setting.Setting, raw string) bool {
	if s.Kind == setting.Owned {
		return false
	}
	if s.Kind == setting.Switch {
		_, known := conf.SwitchWord(raw)
		return !known && s.Name != "SITREP_TUI_READONLY"
	}
	return s.Check(raw) != nil
}

func (e Env) configGet(name string) error {
	if err := e.store().Check(); err != nil {
		return err
	}
	s, err := e.findSetting(name)
	if err != nil {
		return err
	}
	r := e.configRow(s)
	fmt.Fprintf(e.Stdout, "%s: %s (%s)\n", r.Name, shown(r.Value), r.Source)
	if env := e.Getenv(s.Name); env != "" {
		if r.File != "" {
			fmt.Fprintf(e.Stdout, "sitrep sees the environment of this shell here, and that beats sitrep.conf, which says %q\n", r.File)
		} else {
			fmt.Fprintln(e.Stdout, "sitrep sees the environment of this shell here, and that beats sitrep.conf")
		}
		if notRead(s, env) {
			fmt.Fprintf(e.Stdout, "the environment holds %q, which sitrep does not read as written, so it uses %s\n", env, shown(r.Value))
		}
	} else if r.File != "" && notRead(s, r.File) {
		fmt.Fprintf(e.Stdout, "sitrep.conf holds %q, which sitrep does not read as written, so it uses %s\n", r.File, shown(r.Value))
	}
	return nil
}

func (e Env) configSet(name, value string, dry bool) error {
	return e.configChange(name, &value, dry)
}

func (e Env) configUnset(name string, dry bool) error {
	return e.configChange(name, nil, dry)
}

// configChange sets or, when value is nil, removes the line of one setting.
func (e Env) configChange(name string, value *string, dry bool) error {
	if err := e.store().Check(); err != nil {
		return err
	}
	s, err := e.findSetting(name)
	if err != nil {
		return err
	}
	if s.Kind == setting.Owned {
		return s.Check("")
	}
	if value != nil {
		if err := s.Check(*value); err != nil {
			return err
		}
	}
	c := e.conf()
	body, err := c.ReadBody()
	if err != nil {
		return err
	}
	names := []string{s.Name}
	out, _, err := conf.EditNames(body, []conf.Change{{Name: s.Name, Value: value}}, names)
	if err != nil {
		return err
	}
	if conf.OtherLinesOf(out, names) != conf.OtherLinesOf(body, names) {
		return errors.New("the change would alter another line of sitrep.conf, so nothing was written")
	}
	fileOnly := conf.Conf{File: c.File, Getenv: func(string) string { return "" }}
	was := s.Read(fileOnly)
	var now string
	if value != nil {
		// what the program would read after the write, which may differ from the text typed (zh is zh-Hans, 86400 is 24h0m0s)
		now = s.Read(conf.Conf{File: c.File + ".none", Getenv: func(k string) string {
			if k == s.Name {
				return *value
			}
			return ""
		}})
	} else {
		now = s.Read(conf.Conf{File: c.File + ".none", Getenv: func(string) string { return "" }})
	}
	inFile := c.FromFile(s.Name)
	same := out == body || value != nil && inFile != "" && was == now
	if same {
		if value == nil {
			fmt.Fprintf(e.Stdout, "%s has no line in sitrep.conf: nothing to remove\n", s.Name)
		} else {
			fmt.Fprintf(e.Stdout, "%s is already %s in sitrep.conf: nothing changed\n", s.Name, shown(now))
		}
		e.configEnvNote(s)
		return nil
	}
	verb := ""
	if dry {
		verb = "would change "
	}
	var saved string
	if !dry {
		if body != "" { // a file that is not there has nothing to save
			var err error
			if saved, err = c.Backup(body, e.Clock.Now()); err != nil {
				return fmt.Errorf("sitrep.conf was not changed, since its copy could not be saved: %w", err)
			}
		}
		if err := os.MkdirAll(filepath.Dir(c.Target()), 0o700); err != nil {
			return fmt.Errorf("sitrep.conf was not changed: %w", err)
		}
		if err := c.WriteBody(out, body); err != nil {
			return fmt.Errorf("sitrep.conf was not changed: %w", err)
		}
	}
	src := "default"
	if value != nil {
		src = "file"
	}
	fmt.Fprintf(e.Stdout, "%s%s: %s -> %s (%s)\n", verb, s.Name, shown(was), shown(now), src)
	e.configEnvNote(s)
	if saved != "" {
		fmt.Fprintf(e.Stdout, "the old file is saved as %s\n", saved)
	}
	if s.Restart {
		fmt.Fprintln(e.Stdout, "a running dashboard reads this when it starts: restart it to see the change")
	} else {
		fmt.Fprintln(e.Stdout, "shows at the next call of sitrep or a hook")
	}
	return nil
}

// configEnvNote says that the environment of this shell beats the file for a setting.
func (e Env) configEnvNote(s setting.Setting) {
	if v := e.Getenv(s.Name); v != "" {
		fmt.Fprintf(e.Stdout, "the environment of this shell sets %s=%q and wins here; the file says otherwise\n", s.Name, v)
	}
}
