//go:build !unix

package cli

import "errors"

func execClaude(dir string, args []string) error {
	return errors.New("sitrep branch needs a Unix system; run it with --print")
}
