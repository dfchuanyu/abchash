//go:build windows

package updater

import (
	"fmt"
	"os"
	"os/exec"
)

// execRestart on Windows spawns the new binary and exits.
// Windows does not support exec-in-place (execve), so we keep the
// existing batch-script approach for the binary swap; this function
// is only used when the binary is already in place and we just need
// to launch it.
func execRestart(exePath string) error {
	cmd := exec.Command(exePath, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("restart failed: %w", err)
	}
	os.Exit(0)
	return nil
}
