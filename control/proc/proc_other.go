//go:build !windows

package proc

import (
	"os"
	"os/exec"
	"syscall"
)

func hide(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// job - the program's process group.
type job struct{ pid int }

func hold(p *os.Process) job   { return job{p.Pid} }
func (j job) kill(*os.Process) { _ = syscall.Kill(-j.pid, syscall.SIGKILL) }
func (j job) end()             { _ = syscall.Kill(-j.pid, syscall.SIGKILL) }
