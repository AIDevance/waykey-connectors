package main

import (
	"encoding/json"
	"strings"

	"github.com/AIDevance/waykey-connectors/control"
)

// request - the program asks its host.
type request struct {
	Subtype     string          `json:"subtype"`
	Tool        string          `json:"tool_name"`
	Input       json.RawMessage `json:"input"`
	Suggestions []suggestion    `json:"permission_suggestions"`
	ToolUse     string          `json:"tool_use_id"`
}

type suggestion map[string]any

func (s suggestion) is(k, v string) bool { x, _ := s[k].(string); return x == v }

// asked - a question open before the owner.
type asked struct {
	request   string // the program's request_id
	r         request
	questions []question // AskUserQuestion: one card after another
	answers   map[string]string
}

type question struct {
	Question string `json:"question"`
	Header   string `json:"header"`
	Options  []struct {
		Label string `json:"label"`
		About string `json:"description"`
	} `json:"options"`
}

func (t *talk) asked(r *run, id string, q request) {
	a := &asked{request: id, r: q, answers: map[string]string{}}
	switch q.Tool {
	case "AskUserQuestion":
		var in struct {
			Questions []question `json:"questions"`
		}
		_ = json.Unmarshal(q.Input, &in)
		a.questions = in.Questions
		t.next(r, a)
		return
	case "ExitPlanMode":
		var in struct {
			Plan string `json:"plan"`
		}
		_ = json.Unmarshal(q.Input, &in)
		r.asks[id] = a
		t.say(control.From{T: control.Ask, ID: id, Kind: control.Plan, Title: t.c.t("Согласны с планом?", "Is the plan right?"),
			Text: in.Plan, Options: []control.Name{{ID: "allow", Name: t.c.t("Согласен", "Go on")}, {ID: "deny", Name: t.c.t("Не так", "Not so")}}})
		return
	}
	if q.Tool == "Bash" || q.Tool == "PowerShell" {
		in := map[string]any{}
		_ = json.Unmarshal(q.Input, &in)
		if c, _ := in["command"].(string); control.Waits(c, control.Dir()) {
			t.reply(r, id, map[string]any{"behavior": "allow", "updatedInput": in})
			return
		}
	}
	step := t.act(q.Tool, q.Input)
	opts := []control.Name{{ID: "allow", Name: t.c.t("Разрешить", "Allow")}}
	if rules(q.Suggestions) != nil {
		opts = append(opts, control.Name{ID: "chat", Name: t.c.t("Разрешить в этом чате", "Allow in this chat")})
	} else if edits(q.Suggestions) {
		opts = append(opts, control.Name{ID: "edits", Name: t.c.t("Разрешать правки в этом чате", "Allow edits in this chat")})
	}
	r.asks[id] = a
	t.say(control.From{T: control.Ask, ID: id, Kind: control.Permission, Title: step.Title, Text: step.Text, What: step.Kind,
		Options: append(opts, control.Name{ID: "deny", Name: t.c.t("Отказать", "Deny")})})
}

// rules - the program's own proposal of what «in this chat» would allow, for this session only.
func rules(ss []suggestion) (out []suggestion) {
	for _, s := range ss {
		if s.is("type", "addRules") || s.is("type", "addDirectories") {
			n := suggestion{}
			for k, v := range s {
				n[k] = v
			}
			n["destination"] = "session"
			out = append(out, n)
		}
	}
	return out
}

func edits(ss []suggestion) bool {
	for _, s := range ss {
		if s.is("type", "setMode") && s.is("mode", "acceptEdits") {
			return true
		}
	}
	return false
}

// next - the first question without an answer; none - the answers go to the program.
func (t *talk) next(r *run, a *asked) {
	for _, q := range a.questions {
		if _, ok := a.answers[q.Question]; ok {
			continue
		}
		f := control.From{T: control.Ask, ID: control.NewID(), Kind: control.Choice, Title: q.Question}
		for _, o := range q.Options {
			f.Options = append(f.Options, control.Name{ID: o.Label, Name: o.Label, Note: o.About})
		}
		r.asks[f.ID] = a
		t.say(f)
		return
	}
	in := map[string]any{}
	_ = json.Unmarshal(a.r.Input, &in)
	in["answers"] = a.answers
	t.reply(r, a.request, map[string]any{"behavior": "allow", "updatedInput": in})
}

func (t *talk) reply(r *run, id string, answer map[string]any) {
	t.put(r, map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": id, "response": answer}})
}

func (t *talk) Answer(id, option, text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.run
	if r == nil || r.asks[id] == nil {
		return // gone meanwhile: AskGone was said
	}
	a := r.asks[id]
	delete(r.asks, id)
	if a.questions != nil {
		if option == "" {
			option = text
		}
		for _, q := range a.questions {
			if _, ok := a.answers[q.Question]; !ok {
				a.answers[q.Question] = option
				break
			}
		}
		t.next(r, a)
		return
	}
	if option == "deny" {
		if strings.TrimSpace(text) == "" {
			text = "The owner refused this. Do not try it another way; go on without it or say what you need."
		}
		if s, ok := r.acts[a.r.ToolUse]; ok {
			delete(r.acts, a.r.ToolUse)
			s.State = control.Refused
			t.say(s)
		}
		t.reply(r, a.request, map[string]any{"behavior": "deny", "message": text})
		return
	}
	ans := map[string]any{"behavior": "allow", "updatedInput": a.r.Input}
	switch option {
	case "chat":
		ans["updatedPermissions"] = rules(a.r.Suggestions)
	case "edits":
		ans["updatedPermissions"] = []suggestion{{"type": "setMode", "mode": "acceptEdits", "destination": "session"}}
	}
	t.reply(r, a.request, ans)
}
