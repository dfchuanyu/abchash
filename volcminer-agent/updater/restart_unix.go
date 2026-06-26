//go:build !windows

package updater

import (
	"os"
	"syscall"
)

// execRestart replaces the current process image in-place using execve(2).
// The PID stays the same; the new binary starts from scratch in the same
// process slot. No child process is spawned and the old process never calls
// os.Exit — from the OS/supervisor perspective the process never died.
func execRestart(exePath string) error {
	return syscall.Exec(exePath, os.Args, os.Environ())
}
