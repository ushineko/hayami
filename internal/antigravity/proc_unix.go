//go:build unix

package antigravity

import (
	"os/exec"
	"syscall"
)

// isolate puts the subprocess in its own process group so cancellation kills
// any descendant that inherited stdout, preventing a hung wait.
func isolate(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err == nil {
			return nil
		}
		return cmd.Process.Kill()
	}
}
