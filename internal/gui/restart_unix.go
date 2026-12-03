//go:build !windows

package gui

import "syscall"

// replaceProcess runs a program in this process's place, so whatever started
// the panel -- a login entry, a service, a shell -- still has it.
func replaceProcess(path string, args, env []string) error {
	return syscall.Exec(path, args, env) //nolint:gosec,wrapcheck // the panel's own path; startAgain wraps it
}
