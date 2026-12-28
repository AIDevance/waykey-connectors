package proc

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	k32       = syscall.NewLazyDLL("kernel32.dll")
	create    = k32.NewProc("CreateJobObjectW")
	inform    = k32.NewProc("SetInformationJobObject")
	assign    = k32.NewProc("AssignProcessToJobObject")
	terminate = k32.NewProc("TerminateJobObject")
)

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000 /* CREATE_NO_WINDOW */, HideWindow: true}
}

// job - a Job Object: its programs end with its last handle, and that one is this program's.
type job struct{ h syscall.Handle }

// limits - JOBOBJECT_EXTENDED_LIMIT_INFORMATION.
type limits struct {
	processTime, jobTime int64
	flags                uint32
	min, max             uintptr
	active               uint32
	affinity             uintptr
	priority, scheduling uint32
	io                   [6]uint64
	memory               [4]uintptr
}

func hold(p *os.Process) job {
	h, _, _ := create.Call(0, 0)
	if h == 0 {
		return job{}
	}
	l := limits{flags: 0x2000 /* KILL_ON_JOB_CLOSE */}
	const setQuotaTerminate = 0x0101
	ok, _, _ := inform.Call(h, 9, uintptr(unsafe.Pointer(&l)), unsafe.Sizeof(l))
	if ok != 0 {
		var ph syscall.Handle
		if ph, _ = syscall.OpenProcess(setQuotaTerminate, false, uint32(p.Pid)); ph != 0 {
			ok, _, _ = assign.Call(h, uintptr(ph))
			_ = syscall.CloseHandle(ph)
		} else {
			ok = 0
		}
	}
	if ok == 0 {
		_ = syscall.CloseHandle(syscall.Handle(h))
		return job{}
	}
	return job{syscall.Handle(h)}
}

func (j job) kill(p *os.Process) {
	if j.h == 0 {
		_ = p.Kill()
		return
	}
	_, _, _ = terminate.Call(uintptr(j.h), 1)
}

// end - the program is gone: what it left running goes too.
func (j job) end() {
	if j.h != 0 {
		_, _, _ = terminate.Call(uintptr(j.h), 1)
		_ = syscall.CloseHandle(j.h)
	}
}
