package state

// SessionFile is a file in a session's folder.
type SessionFile struct {
	Name  string
	Saved bool // a backup saves it; the others describe a moment that has passed
}

// SessionFiles are the files of a session, the names that Store.Path is given for one. A new file is a row here: a test fails for a name that
// code asks for and that is not here, and for a row that docs/STATE-LAYOUT.md or docs/BACKUP.md does not list.
var SessionFiles = []SessionFile{
	{"alias", true}, {"cwd", true}, {"notes", true}, {"pinned", true}, {"queue", true},
	{"state", false}, {"count", false}, {"stamp", false}, {"pending", false}, {"lock", false},
	{"nudge", false}, {"context", false}, {"blocked", false}, {"snooze", false}, {"parent", false}, {"report", false}, {"continued", false},
}

// SavedFiles are the names of the files of a session that a backup saves, in the order of SessionFiles.
func SavedFiles() []string {
	var out []string
	for _, f := range SessionFiles {
		if f.Saved {
			out = append(out, f.Name)
		}
	}
	return out
}
