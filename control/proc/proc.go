// Package proc - an AI's program run for a conversation: no window of its own, its lines read whole, and everything it
// started ends with it.
package proc

import (
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Proc - a program that runs.
type Proc struct {
	cmd  *exec.Cmd
	jmu  sync.Mutex
	job  job
	gone bool
	in   io.WriteCloser
	mu   sync.Mutex
	more *sync.Cond
	q    [][]byte // the lines to it, in their order
	over bool     // no more of them
	tail *tail
	done chan struct{}
	err  error
}

// Start - cmd started; each line it says goes to line (never two at once), then ended, once, when it is gone.
func Start(cmd *exec.Cmd, line func([]byte), ended func(error)) (*Proc, error) {
	p := &Proc{cmd: cmd, tail: &tail{}, done: make(chan struct{})}
	p.more = sync.NewCond(&p.mu)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	p.in, cmd.Stderr = in, p.tail
	cmd.WaitDelay = 5 * time.Second // what it left behind may hold its error output
	hide(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p.job = hold(cmd.Process) // before the goroutine: Kill finds it
	go p.write()
	go func() {
		lines(out, line)
		p.end()
		p.err = cmd.Wait()
		p.jmu.Lock()
		p.gone = true
		p.job.end()
		p.jmu.Unlock()
		close(p.done)
		ended(p.err)
	}()
	return p, nil
}

// Put - a line for its input. It never waits: a program that does not read must not hold the one who hears it.
func (p *Proc) Put(b []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.over {
		p.q = append(p.q, append(b, '\n'))
		p.more.Signal()
	}
}

// write - the lines put, one after another; its input is closed after the last one.
func (p *Proc) write() {
	defer p.in.Close()
	for {
		p.mu.Lock()
		for len(p.q) == 0 && !p.over {
			p.more.Wait()
		}
		q := p.q
		p.q = nil
		p.mu.Unlock()
		if len(q) == 0 {
			return
		}
		for _, b := range q {
			if _, err := p.in.Write(b); err != nil {
				p.end()
				return
			}
		}
	}
}

func (p *Proc) end() {
	p.mu.Lock()
	p.over = true
	p.more.Signal()
	p.mu.Unlock()
}

// Finish - its input is over: it has d to end by itself, then it and all it started are ended. Returns when it is gone.
func (p *Proc) Finish(d time.Duration) {
	p.end()
	select {
	case <-p.done:
	case <-time.After(d):
		p.Kill()
		<-p.done
	}
}

// Kill - it and all it started, now.
func (p *Proc) Kill() {
	p.jmu.Lock()
	defer p.jmu.Unlock()
	if !p.gone {
		p.job.kill(p.cmd.Process)
	}
}

// Errors - the end of what it said on its error output.
func (p *Proc) Errors() string { return p.tail.String() }

// Why - one line of the program's last words for a person: the last one that names an error, else the last one. Before it
// there may be warnings.
func (p *Proc) Why() string { return why(p.Errors()) }

func why(said string) string {
	last, named := "", ""
	for l := range strings.Lines(said) {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		if last = l; strings.Contains(strings.ToLower(l), "error") {
			named = l
		}
	}
	if named != "" {
		return named
	}
	return last
}

// tail - the last 2 KB written.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, b...)
	if n := len(t.b) - 2048; n > 0 {
		t.b = append([]byte(nil), t.b[n:]...)
	}
	return len(b), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(strings.ToValidUTF8(string(t.b), ""))
}
