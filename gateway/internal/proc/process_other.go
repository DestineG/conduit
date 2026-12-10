//go:build !windows

package proc

import (
	"os/exec"
	"syscall"
)

// ConfigureChild places the child in its own process group so the entire tree can be terminated.
func ConfigureChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// AttachKillOnClose returns a cleanup function that terminates the child process group.
func AttachKillOnClose(cmd *exec.Cmd) func() {
	if cmd == nil || cmd.Process == nil {
		return func() {}
	}
	pid := cmd.Process.Pid
	return func() {
		_ = syscall.Kill(-pid, syscall.SIGTERM)
		_ = syscall.Kill(-pid, syscall.SIGKILL)
	}
}
