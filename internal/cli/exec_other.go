//go:build !unix

package cli

import "errors"

func execClaude(dir string, args []string) error {
	return errors.New("starting claude needs a Unix system; run the command with --print")
}
