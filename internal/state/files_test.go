package state

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestEveryNameThatCodeAsksStorePathForIsASessionFile(t *testing.T) {
	re := regexp.MustCompile(`\.Path\(\s*(?:[^(),]|\([^()]*\))+,\s*"([a-z]+)"\s*\)`)
	known := map[string]bool{}
	for _, f := range SessionFiles {
		known[f.Name] = true
	}
	seen := map[string]bool{}
	for _, root := range []string{"../../internal", "../../cmd"} {
		filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			b, _ := os.ReadFile(path)
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				seen[m[1]] = true
				if !known[m[1]] {
					t.Errorf("%s asks for the file %q, which is not a row of SessionFiles", path, m[1])
				}
			}
			return nil
		})
	}
	if len(seen) < 10 {
		t.Fatalf("the scan found only %d names: is the pattern wrong? %v", len(seen), seen)
	}
}

func TestTheDocsListEverySessionFile(t *testing.T) {
	layout, err := os.ReadFile("../../docs/STATE-LAYOUT.md")
	if err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile("../../docs/BACKUP.md")
	if err != nil {
		t.Fatal(err)
	}
	var notSaved string
	for _, l := range strings.Split(string(backup), "\n") {
		if strings.HasPrefix(l, "Not saved:") {
			notSaved = l
		}
	}
	if notSaved == "" {
		t.Fatal("docs/BACKUP.md has no line that starts with Not saved:")
	}
	for _, f := range SessionFiles {
		if !regexp.MustCompile(`(?m)^\s+` + f.Name + `\s`).Match(layout) {
			t.Errorf("docs/STATE-LAYOUT.md does not list the file %s of a session", f.Name)
		}
		if got := strings.Contains(notSaved, "`"+f.Name+"`"); got == f.Saved {
			t.Errorf("docs/BACKUP.md: %s is saved=%v, and the Not saved line says otherwise", f.Name, f.Saved)
		}
	}
}

func TestEveryFileOfTheOldLayoutBecameASessionFile(t *testing.T) {
	known := map[string]bool{}
	for _, f := range SessionFiles {
		known[f.Name] = true
	}
	for ext, l := range legacyFiles {
		if !known[l.file] {
			t.Errorf("the old extension %s became %s, which is not a row of SessionFiles", ext, l.file)
		}
	}
}
