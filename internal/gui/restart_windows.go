package gui

import (
	"os"
	"os/exec"
)

// replaceProcess starts the program; this process ends after it.
func replaceProcess(path string, args, env []string) error {
	cmd := exec.Command(path, args[1:]...) //nolint:gosec,noctx // the panel's own path, and it outlives this process
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Start()
}
