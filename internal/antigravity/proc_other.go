//go:build !unix

package antigravity

import "os/exec"

// isolate kills the subprocess directly on platforms without POSIX process
// groups; WaitDelay bounds how long Run waits on any surviving descendant.
func isolate(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return cmd.Process.Kill()
	}
}
