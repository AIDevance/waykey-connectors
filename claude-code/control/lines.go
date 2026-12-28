package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
)

// line - what the program says, the parts this block reads.
type line struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`

	Session string `json:"session_id"`
	Model   string `json:"model"` // init
	UUID    string `json:"uuid"`
	Replay  bool   `json:"isReplay"`
	Parent  string `json:"parent_tool_use_id"`
	Error   string `json:"error"` // assistant: why the provider refused

	Task       string `json:"task_id"` // task_started, task_notification
	Background bool   `json:"is_backgrounded"`
	Patch      struct {
		Background bool `json:"is_backgrounded"`
	}

	Command string `json:"command_uuid"` // command_lifecycle
	State   string `json:"state"`

	Message struct {
		Model   string          `json:"model"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	Meta []struct {
		ID       string `json:"id"`
		Decision struct {
			Decision string `json:"decision"`
		} `json:"permission_decision"`
	} `json:"tool_result_meta"`

	RequestID string  `json:"request_id"` // control_request, control_cancel_request
	Request   request `json:"request"`
	Response  struct {
		Subtype   string          `json:"subtype"`
		RequestID string          `json:"request_id"`
		Error     string          `json:"error"`
		Response  json.RawMessage `json:"response"`
	} `json:"response"`

	IsError bool   `json:"is_error"` // result
	Result  string `json:"result"`
	Reason  string `json:"terminal_reason"`
	Origin  struct {
		Kind string `json:"kind"`
	} `json:"origin"`
	Usage struct {
		In    int64 `json:"input_tokens"`
		New   int64 `json:"cache_creation_input_tokens"`
		Cache int64 `json:"cache_read_input_tokens"`
		Out   int64 `json:"output_tokens"`
	} `json:"usage"`

	Limit struct {
		Status string `json:"status"`
	} `json:"rate_limit_info"`
}

type piece struct {
	Type  string          `json:"type"`
	Text  string          `json:"text"`
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
	Of    string          `json:"tool_use_id"`
	Bad   bool            `json:"is_error"`
}

func (t *talk) line(r *run, b []byte) {
	var m line
	if json.Unmarshal(b, &m) != nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	switch m.Type {
	case "control_response":
		if f := r.replies[m.Response.RequestID]; f != nil {
			delete(r.replies, m.Response.RequestID)
			f(m.Response.Subtype == "success", m.Response.Error)
		}
	case "control_request":
		if m.Request.Subtype == "can_use_tool" {
			t.asked(r, m.RequestID, m.Request)
		} else { // nothing else is this block's to answer
			t.put(r, map[string]any{"type": "control_response", "response": map[string]any{"subtype": "error",
				"request_id": m.RequestID, "error": "not supported"}})
		}
	case "control_cancel_request":
		for id, a := range r.asks {
			if a.request == m.RequestID {
				delete(r.asks, id)
				t.say(control.From{T: control.AskGone, ID: id})
			}
		}
	case "command_lifecycle":
		switch m.State {
		case "started":
			r.started[m.Command] = true
			t.begin(r, m.Command, "")
		case "completed":
			if !r.started[m.Command] { // it is in the session already: done, or cut off by a fall
				if r.open == m.Command {
					r.open = ""
				}
				t.say(control.From{T: control.Known, ID: m.Command})
			}
		}
	case "system":
		t.system(r, m)
	case "rate_limit_event":
		r.limit = m.Limit.Status == "rejected"
	case "user":
		t.results(r, m)
	case "assistant":
		t.words(r, m)
	case "result":
		t.result(r, m)
	}
}

func (t *talk) system(r *run, m line) {
	switch m.Subtype {
	case "init":
		t.used = true
		if m.Session != "" && m.Session != t.session { // /clear begins another one
			t.session = m.Session
			t.ready(r)
		}
		if r.turn == nil {
			t.begin(r, "", m.Model) // it goes on by itself
		} else if r.turn.model == "" {
			r.turn.model = m.Model
		}
	case "task_started", "task_updated": // a command goes on by itself from its start, or is let go on by itself later
		if m.Background || m.Patch.Background {
			r.busy[m.Task] = true
			t.ready(r)
		}
	case "task_notification":
		if r.busy[m.Task] {
			delete(r.busy, m.Task)
			t.ready(r)
		}
	}
}

func (t *talk) begin(r *run, id, model string) {
	if r.turn != nil {
		if r.turn.id == "" {
			r.turn.id = id
		}
		return
	}
	r.turn = &turn{id: id, model: model, begun: time.Now()}
	r.limit, r.login = false, false
	t.say(control.From{T: control.Begin, ID: id, Model: called(model)})
	if r.early && id == r.open {
		t.halt(r)
	}
}

// results - the order kept («read»), or what a step brought.
func (t *talk) results(r *run, m line) {
	if m.Replay {
		if m.UUID != "" && m.UUID == r.last {
			t.say(control.From{T: control.Taken, ID: m.UUID})
		}
		return
	}
	var ps []piece
	if json.Unmarshal(m.Message.Content, &ps) != nil {
		return
	}
	no := map[string]bool{}
	for _, x := range m.Meta {
		no[x.ID] = x.Decision.Decision == "reject"
	}
	for _, p := range ps {
		a, ok := r.acts[p.Of]
		if p.Type != "tool_result" || !ok {
			continue
		}
		delete(r.acts, p.Of)
		switch {
		case no[p.Of]:
			a.State = control.Refused
		case p.Bad:
			a.State = control.Failed
		default:
			a.State = control.OK
		}
		t.say(a)
	}
}

func (t *talk) words(r *run, m line) {
	switch m.Error {
	case "authentication_failed", "oauth_org_not_allowed":
		r.login = true
	case "rate_limit", "billing_error":
		r.limit = true
	}
	if r.turn != nil && m.Parent == "" && m.Message.Model != "" && !strings.HasPrefix(m.Message.Model, "<") {
		r.turn.model = m.Message.Model // the one that really answers
	}
	var ps []piece
	if json.Unmarshal(m.Message.Content, &ps) != nil {
		return
	}
	for _, p := range ps {
		switch {
		case p.Type == "text" && m.Parent == "" && m.Error == "" && strings.TrimSpace(p.Text) != "":
			t.say(control.From{T: control.Say, Text: full(p.Text)})
		case p.Type == "tool_use" && p.Name != "AskUserQuestion" && p.Name != "ExitPlanMode":
			a := t.act(p.Name, p.Input)
			a.T, a.ID, a.State = control.Act, p.ID, control.Going
			r.acts[p.ID] = a
			t.say(a)
		}
	}
}

// full - the answer to «/context» without its hundred lines of tools and skills: how full the conversation is and of
// what, a line each. Any other text is as it is.
func full(text string) string {
	if !strings.HasPrefix(text, "## Context Usage") {
		return text
	}
	var out []string
	tables := 0
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if s, ok := strings.CutPrefix(l, "**Tokens:** "); ok {
			out = append(out, s, "")
		}
		if strings.HasPrefix(l, "### ") {
			if tables++; tables > 1 {
				break
			}
		}
		c := strings.Split(strings.Trim(l, "| "), "|")
		if tables != 1 || len(c) != 3 || strings.HasPrefix(l, "|-") || strings.Contains(c[0], "Category") {
			continue
		}
		out = append(out, strings.TrimSpace(c[0])+" - "+strings.TrimSpace(c[1])+" ("+strings.TrimSpace(c[2])+")")
	}
	if len(out) < 3 { // not the form known here
		return text
	}
	return strings.Join(out, "\n")
}

func (t *talk) result(r *run, m line) {
	if r.turn == nil {
		t.begin(r, "", "")
	}
	if m.Origin.Kind == "task-notification" {
		r.turn.id = ""
	}
	f := control.From{How: control.Finished, Text: full(m.Result),
		Tokens: &control.Tokens{In: m.Usage.In + m.Usage.New, Out: m.Usage.Out, Cache: m.Usage.Cache}}
	switch {
	case strings.HasPrefix(m.Reason, "aborted") || r.stopping && m.Subtype != "success":
		f.How, f.Text = control.Stopped, ""
	case m.IsError || m.Subtype != "success":
		f.How, f.Why, f.Text = control.Broken, m.Result, ""
		if f.Why == "" {
			f.Why = m.Subtype
		}
		if r.login {
			f.How = control.Login
		} else if r.limit {
			f.How = control.Limit
		}
	}
	t.finish(r, f)
}

// act - a tool's call as a step the owner understands.
func (t *talk) act(tool string, input json.RawMessage) control.From {
	var in struct {
		File     string `json:"file_path"`
		Notebook string `json:"notebook_path"`
		Command  string `json:"command"`
		About    string `json:"description"`
		Pattern  string `json:"pattern"`
		Query    string `json:"query"`
		URL      string `json:"url"`
		Prompt   string `json:"prompt"`
	}
	_ = json.Unmarshal(input, &in)
	if in.File == "" {
		in.File = in.Notebook
	}
	f := control.From{Kind: control.Tool, Title: tool}
	switch tool {
	case "Read":
		f.Kind, f.Title = control.Read, t.short(in.File)
	case "Edit", "Write", "MultiEdit", "NotebookEdit":
		f.Kind, f.Title = control.Edit, t.short(in.File)
	case "Bash", "PowerShell":
		f.Kind, f.Title, f.Text = control.Run, in.About, in.Command
		if f.Title == "" {
			f.Title = in.Command
		}
	case "Grep", "Glob":
		f.Kind, f.Title = control.Search, in.Pattern
	case "WebSearch":
		f.Kind, f.Title = control.Web, in.Query
	case "WebFetch":
		f.Kind, f.Title = control.Web, in.URL
	case "Task", "Agent":
		f.Title, f.Text = in.About, in.Prompt
	}
	if f.Title = cut(f.Title, 200); f.Title == "" {
		f.Title = tool
	}
	f.Text = cut(f.Text, 4000)
	return f
}

// short - a path within the conversation's folder without the folder.
func (t *talk) short(p string) string {
	if r, err := filepath.Rel(t.folder, p); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
