//go:build !windows

package antigravity

import (
	"os/exec"
	"syscall"
)

type processTree struct{}

func startProcessInTree(cmd *exec.Cmd) (*processTree, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &processTree{}, nil
}

func (p *processTree) Terminate(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}

func (p *processTree) Close() {}
