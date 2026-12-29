//go:build !windows

package server

import (
	"os"
	"os/exec"
	"syscall"
)

func setProcAttrs(cmd *exec.Cmd) {
	// Put each app in its own process group so Stop also reaches child processes.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func assignToJob(_ *os.Process) {}

func terminate(p *os.Process) error {
	if err := syscall.Kill(-p.Pid, syscall.SIGTERM); err != nil {
		return p.Signal(syscall.SIGTERM)
	}
	return nil
}

func killProcess(p *os.Process) error {
	if err := syscall.Kill(-p.Pid, syscall.SIGKILL); err != nil {
		return p.Kill()
	}
	return nil
}
