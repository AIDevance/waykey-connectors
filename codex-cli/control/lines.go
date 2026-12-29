package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
)

// item - a piece of a turn: what Codex says or does.
type item struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Client  string `json:"clientId"` // userMessage: the order's ID
	Text    string `json:"text"`
	Command string `json:"command"`
	Actions []struct {
		Type    string `json:"type"`
		Command string `json:"command"`
		Name    string `json:"name"`
		Path    string `json:"path"`
		Query   string `json:"query"`
	} `json:"commandActions"`
	Exit    *int     `json:"exitCode"`
	Status  string   `json:"status"`
	Summary []string `json:"summary"`
	Changes []struct {
		Path string `json:"path"`
		Diff string `json:"diff"`
	} `json:"changes"`
	Server string          `json:"server"`
	Tool   string          `json:"tool"`
	Args   json.RawMessage `json:"arguments"`
	Query  string          `json:"query"`
	Path   string          `json:"path"`
	Prompt string          `json:"prompt"`
	Review string          `json:"review"`
}

type event struct {
	Thread string `json:"threadId"`
	TurnID string `json:"turnId"`
	Item   item   `json:"item"`
	Turn   struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		Error  *struct {
			Message string          `json:"message"`
			Details string          `json:"additionalDetails"`
			Info    json.RawMessage `json:"codexErrorInfo"`
		} `json:"error"`
	} `json:"turn"`
	Goal struct {
		Status string `json:"status"`
	} `json:"goal"`
	Usage struct {
		Total  tokens `json:"total"`
		Last   tokens `json:"last"`
		Window int64  `json:"modelContextWindow"`
	} `json:"tokenUsage"`
	Request json.RawMessage `json:"requestId"`
	Delta   string          `json:"delta"`
}

func (t *talk) line(r *run, b []byte) {
	var m line
	if json.Unmarshal(b, &m) != nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.run != r {
		return
	}
	if m.Method == "" {
		if done := r.replies[string(m.ID)]; done != nil {
			delete(r.replies, string(m.ID))
			done(m)
		}
		return
	}
	if len(m.ID) > 0 {
		t.asked(r, m)
		return
	}
	var e event
	if json.Unmarshal(m.Params, &e) != nil {
		return
	}
	if m.Method == "serverRequest/resolved" { // answered, or over by itself
		for id, a := range r.asks {
			if string(a.request) == string(e.Request) {
				delete(r.asks, id)
				t.say(control.From{T: control.AskGone, ID: id})
			}
		}
		return
	}
	if m.Method == "account/rateLimits/updated" { // of the account, not of a thread
		t.limits(r, m.Params)
		return
	}
	if e.Thread != t.thread || t.thread == "" { // a helper's own thread: its work is a step of ours
		return
	}
	switch m.Method {
	case "turn/started":
		if r.turn != nil {
			return
		}
		if r.id == "" {
			r.id = e.Turn.ID
		}
		t.turns(r, r.id)
	case "item/started":
		t.item(r, e.Item, false)
	case "item/completed":
		t.item(r, e.Item, true)
	case "item/agentMessage/delta":
		if r.turn != nil && e.Delta != "" {
			t.say(control.From{T: control.Part, Text: e.Delta})
		}
	case "thread/tokenUsage/updated":
		r.spent, r.last, r.window = e.Usage.Total, e.Usage.Last, e.Usage.Window
		if r.window > 0 && r.last.All > 0 {
			n := int(r.last.All * 100 / r.window)
			t.say(control.From{T: control.Usage, Full: &n})
		}
	case "thread/goal/updated":
		r.goal = e.Goal.Status == "active"
	case "thread/goal/cleared":
		r.goal = false
	case "turn/completed":
		if r.turn == nil { // one at a time in a thread. A review begins under one id and ends under another (0.157.0)
			return
		}
		t.sweep(r, func() { t.over(r, e) })
	}
}

func (t *talk) over(r *run, e event) {
	f := control.From{How: control.Finished, Text: r.turn.answer}
	switch e.Turn.Status {
	case "completed":
	case "interrupted":
		f.How = control.Stopped
	default:
		f.How, f.Why = control.Broken, e.Turn.Status
		if x := e.Turn.Error; x != nil {
			f.Why = strings.TrimSpace(x.Message + " " + x.Details)
			switch strings.Trim(string(x.Info), `"`) {
			case "usageLimitExceeded", "rateLimitExceeded", "sessionBudgetExceeded":
				f.How = control.Limit
			case "unauthorized":
				f.How = control.Login
			}
		}
	}
	t.finish(r, f)
}

func (t *talk) item(r *run, i item, done bool) {
	w := r.turn
	if done && r.procs[i.ID] {
		delete(r.procs, i.ID)
		if w == nil {
			t.busy(r)
		}
	}
	if w == nil {
		return
	}
	switch i.Type {
	case "userMessage":
		if w.order != "" && !done && (i.Client == "" || i.Client == w.order) {
			t.say(control.From{T: control.Taken, ID: w.order})
		}
	case "agentMessage", "exitedReviewMode":
		if i.Text == "" {
			i.Text = i.Review
		}
		if done && strings.TrimSpace(i.Text) != "" && i.Text != w.answer { // a review is told both ways
			w.answer = i.Text
			t.say(control.From{T: control.Say, Text: i.Text})
		}
	case "reasoning":
		if s := strings.Trim(strings.TrimSpace(strings.Join(i.Summary, " ")), "*"); done && s != "" {
			head, _, _ := strings.Cut(s, "**")
			t.say(control.From{T: control.Act, ID: i.ID, Kind: control.Think, Title: control.Cut(strings.TrimSpace(head), 200), State: control.OK})
		}
	default:
		if i.Type == "fileChange" {
			w.files[i.ID] = i
		}
		a := t.act(i)
		if a.Kind == "" {
			return
		}
		a.T, a.ID, a.State = control.Act, i.ID, control.Going
		w.acts[i.ID] = a
		if done {
			delete(w.acts, i.ID)
			a.State = control.OK
			switch {
			case i.Status == "declined":
				a.State = control.Refused
			case i.Status == "failed", i.Exit != nil && *i.Exit != 0:
				a.State = control.Failed
			}
		}
		t.say(a)
	}
}

// act - an item as a step the owner understands; no kind - nothing to show.
func (t *talk) act(i item) control.From {
	f := control.From{Kind: control.Tool}
	switch i.Type {
	case "commandExecution":
		f.Kind, f.Text = control.Run, bare(i.Command)
		if len(i.Actions) == 1 {
			switch x := i.Actions[0]; x.Type {
			case "read":
				f.Kind, f.Title = control.Read, x.Name
			case "listFiles":
				if f.Kind, f.Title = control.Read, x.Path; x.Path == "" {
					f.Title = filepath.Base(t.folder)
				}
			case "search":
				if x.Query != "" {
					f.Kind, f.Title = control.Search, x.Query
				}
			default:
				f.Text = x.Command
			}
		}
		if f.Title == "" {
			f.Title = control.Cut(first(f.Text), 90) // whole in the text
		}
	case "fileChange":
		f.Kind = control.Edit
		var names, diffs []string
		for _, c := range i.Changes {
			names, diffs = append(names, control.Short(t.folder, c.Path)), append(diffs, c.Diff)
		}
		f.Title, f.Text = strings.Join(names, ", "), strings.Join(diffs, "\n")
	case "mcpToolCall", "dynamicToolCall":
		f.Title, f.Text = control.Served(i.Server, i.Tool, i.Args, t.c.t)
		if i.Server == "" {
			f.Title, f.Text = i.Tool, ""
		}
	case "collabAgentToolCall":
		f.Title = t.c.t("помощник", "a helper")
		if i.Prompt != "" {
			f.Title += ": " + first(i.Prompt)
		}
	case "webSearch":
		f.Kind, f.Title = control.Web, i.Query
	case "imageView":
		f.Kind, f.Title = control.Read, control.Short(t.folder, i.Path)
	case "imageGeneration":
		f.Title = t.c.t("картинка", "a picture")
	case "contextCompaction":
		f.Title = t.c.t("беседа сжата", "the conversation compacted")
	default:
		return control.From{}
	}
	f.Title, f.Text = control.Cut(f.Title, 200), control.Cut(f.Text, 4000)
	return f
}

// bare - a command without the shell it is given to: "…\powershell.exe" -Command 'dir' is dir.
func bare(c string) string {
	for _, k := range []string{" -Command ", " -lc ", " -c "} {
		if i := strings.Index(c, k); i > 0 && i < 120 {
			s := strings.TrimSpace(c[i+len(k):])
			if n := len(s); n > 1 && (s[0] == '"' || s[0] == '\'') && s[n-1] == s[0] {
				s = s[1 : n-1]
			}
			return s
		}
	}
	return c
}

func first(s string) string { s, _, _ = strings.Cut(strings.TrimSpace(s), "\n"); return s }

// full - how full the conversation is, and what is spent of the account's limits.
func (t *talk) full(r *run, limits json.RawMessage) string {
	out := []string{t.c.t("Беседа ещё пустая", "The conversation is empty yet")}
	if r.window > 0 && r.last.All > 0 {
		out[0] = fmt.Sprintf(t.c.t("Беседа заполнена на %d%%: %d тыс. из %d тыс. токенов", "The conversation is %d%% full: %dk of %dk tokens"),
			r.last.All*100/r.window, r.last.All/1000, r.window/1000)
	}
	t.limits(r, limits)
	for _, w := range r.quotas {
		if w == nil {
			continue
		}
		s := fmt.Sprintf(t.c.t("Лимит, %s: израсходовано %d%%", "The limit, %s: %d%% used"), t.span(w.Mins), w.Used)
		if w.Reset > 0 {
			s += t.c.t(", обновится ", ", renewed ") + time.Unix(w.Reset, 0).Format("02.01 15:04")
		}
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}

// quota - one of the account's limits as Codex tells it.
type quota struct {
	Used  int   `json:"usedPercent"`
	Mins  int   `json:"windowDurationMins"`
	Reset int64 `json:"resetsAt"`
}

// limits - the account's limits, read or renewed (one that is not in b stays as it was), told (t.mu held).
func (t *talk) limits(r *run, b json.RawMessage) {
	var l struct {
		Limits struct {
			ID  string `json:"limitId"`
			One *quota `json:"primary"`
			Two *quota `json:"secondary"`
		} `json:"rateLimits"`
	}
	if json.Unmarshal(b, &l) != nil || l.Limits.ID != "" && l.Limits.ID != "codex" { // of another service of the account
		return
	}
	for i, q := range []*quota{l.Limits.One, l.Limits.Two} {
		if q != nil {
			r.quotas[i] = q
		}
	}
	var qs []control.Quota
	for i, q := range r.quotas {
		if q != nil {
			qs = append(qs, control.Quota{ID: []string{"primary", "secondary"}[i], Name: t.span(q.Mins), Used: q.Used, Renew: q.Reset})
		}
	}
	if len(qs) > 0 {
		t.say(control.From{T: control.Usage, Limits: qs})
	}
}

func (t *talk) span(mins int) string {
	switch mins { // the two there are, in the words Claude Code's block says them
	case 300:
		return t.c.t("5 часов", "5 hours")
	case 7 * 1440:
		return t.c.t("неделя", "a week")
	}
	if mins >= 1440 {
		return fmt.Sprintf(t.c.t("%d дн.", "%d days"), mins/1440)
	}
	return fmt.Sprintf(t.c.t("%d ч.", "%d hours"), mins/60)
}
