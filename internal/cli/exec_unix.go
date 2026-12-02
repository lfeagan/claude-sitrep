//go:build unix

package cli

import (
	"os"
	"os/exec"
	"syscall"
)

// execClaude replaces this program with claude, run from dir, so that the terminal belongs to it and nothing of sitrep waits behind it.
func execClaude(dir string, args []string) error {
	path, err := exec.LookPath("claude")
	if err != nil {
		return err
	}
	if err := os.Chdir(dir); err != nil {
		return err
	}
	return syscall.Exec(path, append([]string{"claude"}, args...), os.Environ())
}
