//go:build !windows

package procx

import "os/exec"

func configureChild(cmd *exec.Cmd) {}

func attachKillOnClose(cmd *exec.Cmd) func() {
	return func() {
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	}
}
