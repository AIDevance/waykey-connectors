package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
	"github.com/AIDevance/waykey-connectors/control/proc"
)

// Terms: how long the program may take to end a turn when stopped, and to go when its input is over.
var stopTerm, closeTerm = 10 * time.Second, 5 * time.Second

// line - a message of app-server (JSON-RPC without its version): an answer has no method, a notification no id.
type line struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// talk - one conversation: a thread of Codex, one program at a time.
type talk struct {
	c      *codex
	say    func(control.From)
	folder string

	mu     sync.Mutex
	model  string
	effort string
	rights string
	thread string
	run    *run
	closed bool
	gone   sync.WaitGroup // the programs that have not ended yet
}

// run - one life of the program.
type run struct {
	p        *proc.Proc
	n        int
	replies  map[string]func(line)
	own      settings // the owner's own choice in Codex's settings: for a model or an effort not chosen here
	ready    bool
	fresh    bool // the thread is being made anew: «New conversation»
	waiting  []order
	open     *order // given, its turn has not ended
	id       string // of the turn Codex answered with: the one it is stopped by
	turn     *turn
	stopping bool
	early    bool // stopped before its turn began
	asks     map[string]*asked
	procs    map[string]bool // the commands left running in the background, by their item
	told     int             // how many of them Waykey knows of
	spent    tokens
	last     tokens
	window   int64
	goal     bool      // it goes to a goal by itself, turn after turn
	quotas   [2]*quota // the account's limits, the shorter one first
}

type settings struct {
	Model  string `json:"model"`
	Effort string `json:"model_reasoning_effort"`
}

type order struct{ id, action, text string }

type turn struct {
	id     string // Codex's
	order  string // "" - Codex went on by itself
	answer string
	begun  time.Time
	base   tokens
	acts   map[string]control.From
	files  map[string]item // changes of files by their item: a permission names only it
}

type tokens struct {
	In     int64 `json:"inputTokens"`
	Cached int64 `json:"cachedInputTokens"`
	Out    int64 `json:"outputTokens"`
	All    int64 `json:"totalTokens"`
}

func (c *codex) Open(o control.To, say func(control.From)) (control.Talk, error) {
	if c.exe == "" {
		return nil, errors.New(c.t("Codex CLI на этом компьютере не найден", "The Codex CLI is not found on this computer"))
	}
	if fi, err := os.Stat(o.Folder); err != nil || !fi.IsDir() {
		return nil, errors.New(c.t("нет такой папки: ", "no such folder: ") + o.Folder)
	}
	t := &talk{c: c, say: say, folder: o.Folder, model: o.Model, effort: o.Effort, rights: o.Rights, thread: o.Resume}
	t.mu.Lock()
	defer t.mu.Unlock()
	return t, t.start()
}

// start - the program begins (t.mu held).
func (t *talk) start() error {
	cmd := exec.Command(t.c.exe, args...)
	cmd.Dir = t.folder
	r := &run{replies: map[string]func(line){}, asks: map[string]*asked{}}
	t.say(control.From{T: control.Chat, State: control.Starting})
	t.gone.Add(1)
	p, err := proc.Start(cmd, func(b []byte) { t.line(r, b) }, func(err error) { t.ended(r, err); t.gone.Done() })
	if err != nil {
		t.gone.Done()
		return err
	}
	r.p, t.run = p, r
	t.ask(r, "initialize", hello(), func(m line) {
		t.put(r, map[string]any{"method": "initialized"})
	})
	t.ask(r, "config/read", map[string]any{"cwd": t.folder, "includeLayers": false}, func(m line) {
		var c struct {
			Config settings `json:"config"`
		}
		_ = json.Unmarshal(m.Result, &c)
		r.own = c.Config
		t.begin(r)
	})
	return nil
}

// begin - the thread made, or gone on with (t.mu held).
func (t *talk) begin(r *run) {
	p := map[string]any{"cwd": t.folder, "approvalPolicy": policies[t.rights], "approvalsReviewer": "user", "sandbox": "workspace-write"}
	if m := t.chosen(r); m.Model != "" {
		p["model"] = m.Model
	}
	method := "thread/start"
	if t.thread != "" {
		method, p["threadId"], p["excludeTurns"] = "thread/resume", t.thread, true
	}
	t.ask(r, method, p, func(m line) {
		var a struct {
			Thread struct {
				ID string `json:"id"`
			} `json:"thread"`
		}
		_ = json.Unmarshal(m.Result, &a)
		if a.Thread.ID == "" {
			why := "codex: " + method
			if m.Error != nil {
				why = m.Error.Message
			}
			t.refused(r, why)
			return
		}
		t.thread, r.ready = a.Thread.ID, true
		t.say(control.From{T: control.Chat, State: control.Ready, Resume: t.thread})
		if r.fresh { // «New conversation» is an order: over now
			r.fresh, r.spent, r.last = false, tokens{}, tokens{}
			t.finish(r, control.From{How: control.Finished})
		}
		t.ask(r, "account/rateLimits/read", map[string]any{}, func(m line) { t.limits(r, m.Result) })
		w := r.waiting
		r.waiting = nil
		for _, o := range w {
			t.give(r, o)
		}
	})
}

// refused - no thread (t.mu held): one that Codex no longer has is Lost, the rest ends the program with its reason.
func (t *talk) refused(r *run, why string) {
	low := strings.ToLower(why)
	s := control.From{T: control.Chat, State: control.Closed, Why: why, Resume: t.thread}
	lost := t.thread != "" && (strings.Contains(low, "no rollout found") || strings.Contains(low, "not found"))
	if lost {
		s.State, s.Resume = control.Lost, ""
	} else {
		for _, o := range r.waiting {
			t.say(control.From{T: control.End, ID: o.id, How: control.Broken, Why: why})
		}
	}
	r.waiting = nil
	t.run = nil // what it still says is of no one
	t.say(s)
	r.p.Kill()
}

// chosen - the model and the effort for the next turn: Codex keeps a thread's last ones, so «its own choice» is given by
// name, as its settings have it.
func (t *talk) chosen(r *run) settings {
	s := settings{t.model, t.effort}
	if s.Model == "" {
		s.Model = r.own.Model
	}
	if s.Effort == "" && (t.model == "" || t.model == r.own.Model) {
		s.Effort = r.own.Effort // an effort of the settings may not exist for another model
	}
	return s
}

// ask - a request; done is called with t.mu held.
func (t *talk) ask(r *run, method string, params any, done func(line)) {
	r.n++
	if done != nil {
		r.replies[strconv.Itoa(r.n)] = done
	}
	t.put(r, map[string]any{"id": r.n, "method": method, "params": params})
}

func (t *talk) put(r *run, v any) {
	if b, err := json.Marshal(v); err == nil {
		r.p.Put(b)
	}
}

func (t *talk) Order(id, action, text string) {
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
	if o := (order{id, action, text}); t.run.ready {
		t.give(t.run, o)
	} else {
		t.run.waiting = append(t.run.waiting, o)
	}
}

func words(text string) []any {
	return []any{map[string]any{"type": "text", "text": text, "text_elements": []any{}}}
}

func (t *talk) give(r *run, o order) {
	r.open, r.id, r.early = &o, "", false
	failed := func(m line) {
		if r.open != &o {
			return
		}
		if m.Error == nil {
			var e event
			_ = json.Unmarshal(m.Result, &e)
			r.id = e.Turn.ID
			return
		}
		if r.turn == nil {
			t.turns(r, "")
		}
		t.finish(r, control.From{How: control.Broken, Why: m.Error.Message})
	}
	switch o.action {
	case "":
		p := map[string]any{"threadId": t.thread, "clientUserMessageId": o.id, "input": words(o.text), "cwd": t.folder,
			"approvalPolicy": policies[t.rights], "approvalsReviewer": "user",
			"sandboxPolicy": map[string]any{"type": "workspaceWrite", "writableRoots": []any{}, "networkAccess": false,
				"excludeTmpdirEnvVar": false, "excludeSlashTmp": false}}
		s := t.chosen(r)
		if s.Model != "" {
			p["model"] = s.Model
		}
		if s.Effort != "" {
			p["effort"] = s.Effort
		}
		t.ask(r, "turn/start", p, failed)
	case "compact":
		t.ask(r, "thread/compact/start", map[string]any{"threadId": t.thread}, failed)
	case "review":
		target := map[string]any{"type": "uncommittedChanges"}
		if s := strings.TrimSpace(o.text); s != "" {
			target = map[string]any{"type": "custom", "instructions": s}
		}
		t.ask(r, "review/start", map[string]any{"threadId": t.thread, "target": target, "delivery": "inline"}, failed)
	case "clear":
		t.turns(r, "")
		if len(r.procs) > 0 { // nobody would see them any more
			t.ask(r, "thread/backgroundTerminals/clean", map[string]any{"threadId": t.thread}, nil)
			r.procs = nil
		}
		t.thread, r.ready, r.fresh = "", false, true
		t.begin(r)
	case "context":
		t.turns(r, "")
		t.ask(r, "account/rateLimits/read", map[string]any{}, func(m line) {
			t.finish(r, control.From{How: control.Finished, Text: t.full(r, m.Result)})
		})
	case control.Raw:
		t.raw(r, o)
	default:
		t.turns(r, "")
		t.finish(r, control.From{How: control.Broken, Why: t.c.t("нет такой команды: ", "no such command: ") + o.action})
	}
}

// turns - a turn began (t.mu held): the order's given last, or Codex's own.
func (t *talk) turns(r *run, id string) {
	r.turn = &turn{id: id, begun: time.Now(), base: r.spent, acts: map[string]control.From{}, files: map[string]item{}}
	if r.open != nil {
		r.turn.order = r.open.id
	}
	t.say(control.From{T: control.Begin, ID: r.turn.order, Model: t.called(t.chosen(r).Model)})
	if r.turn.order != "" && r.open.action != "" { // a command is no message in the thread: Codex has it as it begins
		t.say(control.From{T: control.Taken, ID: r.turn.order})
	}
	if r.early {
		t.halt(r)
	}
}

func (t *talk) Set(model, effort, rights string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	d := control.From{T: control.Done, What: control.Set, When: control.Now}
	if policies[rights] == "" {
		d.When, d.Why = "", "no such rights: "+rights
		t.say(d)
		return
	}
	if model != "" {
		t.model = model
	}
	if effort != "" {
		t.effort = effort
	}
	if rights != "" {
		t.rights = rights
	}
	if t.run != nil && t.run.turn != nil {
		d.When = control.Next // every turn is given all of them
	}
	t.say(d)
}

func (t *talk) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.run
	if r == nil || r.stopping {
		return
	}
	if r.goal { // else the next turn begins as this one ends (0.180.0)
		r.goal = false
		t.ask(r, "thread/goal/set", map[string]any{"threadId": t.thread, "status": "paused", "origin": "user"}, nil)
	}
	if r.turn == nil && len(r.waiting) > 0 { // not given yet
		for _, o := range r.waiting {
			t.say(control.From{T: control.End, ID: o.id, How: control.Stopped})
		}
		r.waiting = nil
		return
	}
	if r.turn == nil {
		r.early = r.open != nil // given, not begun yet: stopped as it begins
		return
	}
	t.halt(r)
}

// halt - the turn that goes on is ended (t.mu held).
func (t *talk) halt(r *run) {
	r.stopping, r.early = true, false
	was := r.turn
	if was.id != "" {
		t.ask(r, "turn/interrupt", map[string]any{"threadId": t.thread, "turnId": was.id}, nil)
	}
	time.AfterFunc(stopTerm, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if r.turn == was && r.stopping { // it does not hear: the program is ended, the thread stays
			r.p.Kill()
		}
	})
}

// sweep - before a turn that left its commands unfinished is told as over (t.mu held). Which of them really run Codex knows
// by its list alone: a command that waited for a permission is told before it has a process. Codex ends a stopped turn and
// leaves its commands running (measured with 0.157.0, 29.12): they are ended here; the ones of a turn that ended by itself
// go on. An older Codex that cannot is ended itself with all it started; the thread stays.
func (t *talk) sweep(r *run, done func()) {
	w, open := r.turn, false
	for _, a := range w.acts {
		open = open || a.Kind == control.Run || a.Kind == control.Read || a.Kind == control.Search // a command is one of these
	}
	if !open {
		done()
		return
	}
	t.ask(r, "thread/backgroundTerminals/list", map[string]any{"threadId": t.thread}, func(m line) {
		if r.turn != w {
			return
		}
		if m.Error != nil {
			if r.stopping {
				r.p.Kill()
			} else {
				done()
			}
			return
		}
		var l struct {
			Data []struct {
				Item    string `json:"itemId"`
				Process string `json:"processId"`
			} `json:"data"`
		}
		_ = json.Unmarshal(m.Result, &l)
		r.procs = map[string]bool{}
		left := 0
		for _, x := range l.Data {
			if _, its := w.acts[x.Item]; !its || !r.stopping {
				r.procs[x.Item] = true
				continue
			}
			left++
			t.ask(r, "thread/backgroundTerminals/terminate", map[string]any{"threadId": t.thread, "processId": x.Process}, func(m line) {
				if m.Error != nil {
					r.p.Kill()
				} else if left--; left == 0 && r.turn == w {
					done()
				}
			})
		}
		if left == 0 {
			done()
		}
	})
}

// busy - what goes on in the background is told (t.mu held).
func (t *talk) busy(r *run) {
	if r.told != len(r.procs) {
		r.told = len(r.procs)
		t.say(control.From{T: control.Chat, State: control.Ready, Resume: t.thread, Busy: r.told})
	}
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
	if t.run != r { // left already: refused told why
		return
	}
	t.run = nil
	why := r.p.Why()
	if why == "" {
		why = t.c.t("Codex закрылся", "Codex has closed")
		if err != nil {
			why += " (" + err.Error() + ")"
		}
	}
	r.procs, r.told = nil, 0 // gone with it
	how := control.Broken
	if r.stopping {
		how, why = control.Stopped, ""
	}
	for id := range r.asks {
		t.say(control.From{T: control.AskGone, ID: id})
	}
	if r.turn != nil {
		t.finish(r, control.From{How: how, Why: why})
	} else if r.open != nil {
		t.say(control.From{T: control.End, ID: r.open.id, How: how, Why: why})
	}
	for _, o := range r.waiting {
		t.say(control.From{T: control.End, ID: o.id, How: how, Why: why})
	}
	if t.closed { // Serve tells it
		return
	}
	t.say(control.From{T: control.Chat, State: control.Closed, Why: why, Resume: t.thread})
}

// finish - the turn is over (t.mu held); f - how.
func (t *talk) finish(r *run, f control.From) {
	w := r.turn
	f.T, f.ID, f.Model, f.Ms = control.End, w.order, t.called(t.chosen(r).Model), time.Since(w.begun).Milliseconds()
	if d := (tokens{In: r.spent.In - w.base.In, Cached: r.spent.Cached - w.base.Cached, Out: r.spent.Out - w.base.Out}); d.In > 0 {
		f.Tokens = &control.Tokens{In: d.In - d.Cached, Out: d.Out, Cache: d.Cached}
	}
	for id, a := range w.acts {
		a.State = control.Failed
		if r.procs[id] && f.How == control.Finished {
			a.State, a.Title = control.OK, a.Title+t.c.t(" · работает дальше в фоне", " · goes on in the background")
		}
		t.say(a)
		delete(w.acts, id)
	}
	if r.open != nil && r.open.id == w.order {
		r.open = nil
	}
	r.turn, r.id, r.stopping = nil, "", false
	t.say(f)
	t.busy(r)
}

// called - a model as its list names it.
func (t *talk) called(id string) string {
	var k catalogue
	control.Kept(block, &k)
	for _, m := range k.Models {
		if m.ID == id {
			return m.Name.Name
		}
	}
	return id
}
