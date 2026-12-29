package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
	"github.com/AIDevance/waykey-connectors/control/proc"
)

// Terms: how long the program may take to end a turn when stopped, and to go when its input is over.
var stopTerm, closeTerm = 10 * time.Second, 5 * time.Second

// talk - one conversation: one claude program at a time, its session kept by the program itself.
type talk struct {
	c      *claude
	say    func(control.From)
	folder string

	mu      sync.Mutex
	model   string
	effort  string
	rights  string
	session string
	used    bool // the session exists on the program's side: --resume, not --session-id
	run     *run
	closed  bool
	gone    sync.WaitGroup // the programs that have not ended yet
}

// run - one life of the program.
type run struct {
	p        *proc.Proc
	ready    bool
	waiting  []order // came before it was ready
	turn     *turn
	last     string // the order given last: a turn without its own mark is its
	started  map[string]bool
	open     string // the order given whose turn has not ended
	stopping bool
	early    bool // stopped before its turn began
	limit    bool // the provider said: no more
	login    bool
	acts     map[string]control.From
	asks     map[string]*asked
	replies  map[string]func(ok bool, why string, body json.RawMessage)
	busy     map[string]bool // its works in the background
	words    string          // the last plain line it wrote among its answers: not one of them
}

type order struct{ id, text string }

type turn struct {
	id    string
	model string
	begun time.Time
	mute  bool // the conversation was made shorter, and nothing has been said since
}

func (c *claude) Open(o control.To, say func(control.From)) (control.Talk, error) {
	if c.exe == "" {
		return nil, errors.New(c.t("Claude Code на этом компьютере не найден", "Claude Code is not found on this computer"))
	}
	if fi, err := os.Stat(o.Folder); err != nil || !fi.IsDir() {
		return nil, errors.New(c.t("нет такой папки: ", "no such folder: ") + o.Folder)
	}
	t := &talk{c: c, say: say, folder: o.Folder, model: o.Model, effort: o.Effort, rights: o.Rights, session: o.Resume, used: o.Resume != ""}
	if t.session == "" {
		t.session = control.NewID()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t, t.start()
}

// start - the program begins (t.mu held).
func (t *talk) start() error {
	args := []string{"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--replay-user-messages", "--include-partial-messages", "--permission-prompt-tool", "stdio", "--permission-mode", modes[t.rights],
		"--allowedTools", "mcp__waykey__" + strings.Join(control.Looks, ",mcp__waykey__")}
	if t.model != "" {
		args = append(args, "--model", t.model)
	}
	if t.effort != "" {
		args = append(args, "--effort", t.effort)
	}
	if t.used {
		args = append(args, "--resume", t.session)
	} else {
		args = append(args, "--session-id", t.session)
	}
	cmd := exec.Command(t.c.exe, args...)
	cmd.Dir, cmd.Env = t.folder, environ(os.Environ())
	r := &run{started: map[string]bool{}, acts: map[string]control.From{}, asks: map[string]*asked{},
		replies: map[string]func(bool, string, json.RawMessage){}, busy: map[string]bool{}}
	t.say(control.From{T: control.Chat, State: control.Starting})
	t.gone.Add(1)
	p, err := proc.Start(cmd, func(b []byte) { t.line(r, b) }, func(err error) { t.ended(r, err); t.gone.Done() })
	if err != nil {
		t.gone.Done()
		return err
	}
	r.p, t.run = p, r
	t.request(r, map[string]any{"subtype": "initialize"}, func(ok bool, why string, body json.RawMessage) {
		if ok {
			t.c.begun(body)
		}
		if !ok {
			return // it ends by itself: ended tells why
		}
		r.ready = true
		t.ready(r)
		w := r.waiting
		r.waiting = nil
		for _, o := range w {
			t.give(r, o)
		}
		if len(w) == 0 && t.used {
			t.full(r)
		}
	})
	return nil
}

func (t *talk) ready(r *run) {
	t.say(control.From{T: control.Chat, State: control.Ready, Resume: t.session, Busy: len(r.busy)})
}

// request - a control request; done is called with t.mu held.
func (t *talk) request(r *run, req map[string]any, done func(ok bool, why string, body json.RawMessage)) {
	id := control.NewID()
	if done != nil {
		r.replies[id] = done
	}
	t.put(r, map[string]any{"type": "control_request", "request_id": id, "request": req})
}

func (t *talk) put(r *run, v any) {
	if b, err := json.Marshal(v); err == nil {
		r.p.Put(b)
	}
}

func (t *talk) Order(id, action, text string) {
	switch action {
	case "":
	case control.Raw:
		text = "/" + strings.TrimLeft(strings.TrimSpace(text), "/")
	default:
		text = strings.TrimSpace("/" + action + " " + text)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	if t.run == nil {
		if err := t.start(); err != nil {
			t.say(control.From{T: control.End, ID: id, How: control.Broken, Why: err.Error()})
			return
		}
	}
	if o := (order{id, text}); t.run.ready {
		t.give(t.run, o)
	} else {
		t.run.waiting = append(t.run.waiting, o)
	}
}

func (t *talk) give(r *run, o order) {
	r.last, r.open, r.early = o.id, o.id, false
	t.put(r, map[string]any{"type": "user", "uuid": o.id, "parent_tool_use_id": nil,
		"message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": o.text}}}})
}

func (t *talk) Set(model, effort, rights string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if model != "" {
		t.model = model
	}
	if effort != "" {
		t.effort = effort
	}
	if rights != "" {
		if modes[rights] == "" {
			t.say(control.From{T: control.Done, What: control.Set, Why: "no such rights: " + rights})
			return
		}
		t.rights = rights
	}
	r := t.run
	if r == nil || !r.ready {
		t.say(control.From{T: control.Done, What: control.Set, When: control.Next}) // the start gives it
		return
	}
	var reqs []map[string]any
	if model != "" {
		reqs = append(reqs, map[string]any{"subtype": "set_model", "model": model})
	}
	if effort != "" {
		reqs = append(reqs, map[string]any{"subtype": "apply_flag_settings", "settings": map[string]any{"effortLevel": effort}})
	}
	if rights != "" {
		reqs = append(reqs, map[string]any{"subtype": "set_permission_mode", "mode": modes[rights]})
	}
	when, left, bad := control.Now, len(reqs), ""
	if r.turn != nil {
		when = control.Next
	}
	for _, q := range reqs {
		t.request(r, q, func(ok bool, why string, _ json.RawMessage) {
			if !ok && bad == "" {
				bad = why
			}
			if left--; left == 0 {
				d := control.From{T: control.Done, What: control.Set, When: when}
				if bad != "" {
					d.When, d.Why = "", bad
				}
				t.say(d)
			}
		})
	}
}

func (t *talk) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.run
	if r == nil || r.stopping {
		return
	}
	if r.turn == nil && len(r.waiting) > 0 { // not given yet
		for _, o := range r.waiting {
			t.say(control.From{T: control.End, ID: o.id, How: control.Stopped})
		}
		r.waiting = nil
		return
	}
	if r.turn == nil {
		r.early = r.open != "" // given, not begun yet: stopped as it begins
		return
	}
	t.halt(r)
}

// halt - the turn that goes on is ended (t.mu held).
func (t *talk) halt(r *run) {
	r.stopping, r.early = true, false
	was := r.turn
	t.request(r, map[string]any{"subtype": "interrupt"}, nil)
	time.AfterFunc(stopTerm, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if r.turn == was && r.stopping { // it does not hear: the program is ended, the session stays
			r.p.Kill()
		}
	})
}

func (t *talk) Close() {
	t.mu.Lock()
	t.closed = true
	r := t.run
	t.mu.Unlock()
	if r != nil {
		r.p.Finish(closeTerm)
	}
	t.gone.Wait()
}

// ended - the program is gone.
func (t *talk) ended(r *run, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.run == r {
		t.run = nil
	}
	why := r.p.Why()
	if why == "" {
		why = r.words
	}
	lost := t.used && !r.ready && strings.Contains(strings.ToLower(r.p.Errors()), "no conversation found")
	if why == "" {
		why = t.c.t("Claude Code закрылся", "Claude Code has closed")
		if err != nil {
			why += " (" + err.Error() + ")"
		}
	}
	how := control.Broken
	switch {
	case r.stopping:
		how, why = control.Stopped, ""
	case r.login:
		how = control.Login
	}
	for id := range r.asks {
		t.say(control.From{T: control.AskGone, ID: id})
	}
	if r.turn != nil {
		t.finish(r, control.From{How: how, Why: why})
	} else if !lost && r.last != "" && !r.started[r.last] {
		t.say(control.From{T: control.End, ID: r.last, How: how, Why: why})
	}
	if !lost {
		for _, o := range r.waiting {
			t.say(control.From{T: control.End, ID: o.id, How: how, Why: why})
		}
	}
	if t.closed { // Serve tells it
		return
	}
	s := control.From{T: control.Chat, State: control.Closed, Why: why, Resume: t.session}
	if lost {
		s.State, s.Resume = control.Lost, ""
	}
	t.say(s)
}

// finish - the turn is over (t.mu held); f - how.
func (t *talk) finish(r *run, f control.From) {
	f.T, f.ID, f.Model, f.Ms = control.End, r.turn.id, called(r.turn.model), time.Since(r.turn.begun).Milliseconds()
	for id, a := range r.acts {
		a.State = control.Failed
		t.say(a)
		delete(r.acts, id)
	}
	if r.turn.id == r.open {
		r.open = ""
	}
	r.turn, r.stopping = nil, false
	t.say(f)
	if t.run == r && !t.closed {
		t.full(r)
	}
}

// full - the program is asked how full the conversation is (t.mu held): counted against the size it compacts itself at. An
// older one cannot tell, and nothing is told.
func (t *talk) full(r *run) {
	t.request(r, map[string]any{"subtype": "get_context_usage"}, func(ok bool, _ string, body json.RawMessage) {
		var u struct {
			Percent *float64 `json:"percentage"`
		}
		if ok && json.Unmarshal(body, &u) == nil && u.Percent != nil {
			n := int(*u.Percent + .5)
			t.say(control.From{T: control.Usage, Full: &n})
		}
	})
}
