package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/AIDevance/waykey-connectors/control"
)

// asked - a question open before the owner.
type asked struct {
	request json.RawMessage // Codex's own id of it
	method  string
	params  params
	answers map[string]any // requestUserInput: one card after another
}

type params struct {
	Item    string `json:"itemId"`
	Command string `json:"command"`
	Reason  string `json:"reason"`
	Message string `json:"message"` // an MCP server's question
	Server  string `json:"serverName"`
	Meta    struct {
		Kind    string          `json:"codex_approval_kind"` // toolCall: Codex itself asks, may a tool of the server be used
		Args    json.RawMessage `json:"tool_params"`
		Persist json.RawMessage `json:"persist"`
	} `json:"_meta"`
	Mode      string `json:"mode"`
	URL       string `json:"url"`
	Questions []struct {
		ID       string `json:"id"`
		Question string `json:"question"`
		Options  []struct {
			Label string `json:"label"`
			About string `json:"description"`
		} `json:"options"`
	} `json:"questions"`
	Actions []struct {
		Command string `json:"command"`
	} `json:"commandActions"`
	Network *struct {
		Host string `json:"host"`
	} `json:"networkApprovalContext"`
	Permissions json.RawMessage `json:"permissions"`
	Schema      struct {
		Fields map[string]any `json:"properties"`
	} `json:"requestedSchema"`
}

const (
	askCommand = "item/commandExecution/requestApproval"
	askFiles   = "item/fileChange/requestApproval"
	askMore    = "item/permissions/requestApproval"
	askChoice  = "item/tool/requestUserInput"
	askServer  = "mcpServer/elicitation/request"

	toolCall = "mcp_tool_call"
)

var toolOf = regexp.MustCompile(`run tool "([^"]+)"`)

// asked - Codex waits for an answer (t.mu held).
func (t *talk) asked(r *run, m line) {
	a := &asked{request: m.ID, method: m.Method, answers: map[string]any{}}
	_ = json.Unmarshal(m.Params, &a.params)
	p := a.params
	f := control.From{T: control.Ask, ID: control.NewID(), Kind: control.Permission, What: control.Tool,
		Options: []control.Name{{ID: "allow", Name: t.c.t("Разрешить", "Allow")}, {ID: "chat", Name: t.c.t("Разрешить в этом чате", "Allow in this chat")},
			{ID: "deny", Name: t.c.t("Отказать", "Deny")}}}
	switch m.Method {
	case askCommand:
		c := bare(p.Command)
		if len(p.Actions) == 1 && p.Actions[0].Command != "" {
			c = p.Actions[0].Command
		}
		if control.Waits(c, control.Dir()) { // Waykey's own waiting for an answer
			t.reply(r, a, map[string]any{"decision": "accept"})
			return
		}
		if f.What, f.Title = control.Run, control.Cut(first(c), 90); p.Network != nil && p.Network.Host != "" {
			f.What, f.Title = control.Web, p.Network.Host
		}
		if f.Text = p.Reason; c != f.Title {
			f.Text = strings.TrimSpace(c + "\n" + p.Reason)
		}
	case askFiles:
		f.What, f.Text = control.Edit, p.Reason
		if r.turn != nil {
			s := t.act(r.turn.files[p.Item])
			f.Title, f.Text = s.Title, strings.TrimSpace(p.Reason+"\n"+s.Text)
		}
		if f.Title == "" {
			f.Title = t.c.t("файлы", "files")
		}
	case askMore:
		f.Title, f.Text = t.c.t("Codex просит больше прав", "Codex asks for more rights"), p.Reason
		if f.Text == "" {
			f.Text = string(p.Permissions)
		}
	case askChoice:
		t.next(r, a)
		return
	case askServer:
		if len(p.Schema.Fields) > 0 || strings.Contains(p.Mode, "url") || strings.Contains(p.Mode, "erification") {
			t.reply(r, a, map[string]any{"action": "decline"}) // a form or a page: not in this language yet
			return
		}
		f.Title = p.Message
		tool := toolOf.FindStringSubmatch(p.Message)
		if p.Meta.Kind != toolCall || p.Server == "" || tool == nil {
			f.Options = append(f.Options[:1:1], f.Options[2])
			break
		}
		if p.Server == "waykey" && slices.Contains(control.Looks, tool[1]) {
			t.reply(r, a, map[string]any{"action": "accept", "content": map[string]any{}})
			return
		}
		f.Title, f.Text = control.Served(p.Server, tool[1], p.Meta.Args, t.c.t)
		if !strings.Contains(string(p.Meta.Persist), `"session"`) {
			f.Options = append(f.Options[:1:1], f.Options[2])
		}
	default:
		t.put(r, map[string]any{"id": m.ID, "error": map[string]any{"code": -32601, "message": "not supported by this client"}})
		return
	}
	f.Title, f.Text = control.Cut(f.Title, 200), control.Cut(f.Text, 4000)
	r.asks[f.ID] = a
	t.say(f)
}

// next - the first question without an answer; none - the answers go to Codex.
func (t *talk) next(r *run, a *asked) {
	for _, q := range a.params.Questions {
		if a.answers[q.ID] != nil {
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
	t.reply(r, a, map[string]any{"answers": a.answers})
}

func (t *talk) reply(r *run, a *asked, result any) {
	t.put(r, map[string]any{"id": a.request, "result": result})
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
	switch a.method {
	case askChoice:
		if option == "" {
			option = text
		}
		for _, q := range a.params.Questions {
			if a.answers[q.ID] == nil {
				a.answers[q.ID] = map[string]any{"answers": []string{option}}
				break
			}
		}
		t.next(r, a)
		return
	case askMore:
		give, scope := any(a.params.Permissions), "turn"
		if option == "deny" {
			give = map[string]any{}
		} else if option == "chat" {
			scope = "session"
		}
		t.reply(r, a, map[string]any{"permissions": give, "scope": scope})
	case askServer:
		if option == "deny" {
			t.reply(r, a, map[string]any{"action": "decline"})
		} else if option == "chat" {
			t.reply(r, a, map[string]any{"action": "accept", "content": map[string]any{}, "_meta": map[string]any{"persist": "session"}})
		} else {
			t.reply(r, a, map[string]any{"action": "accept", "content": map[string]any{}})
		}
	default:
		t.reply(r, a, map[string]any{"decision": map[string]string{"allow": "accept", "chat": "acceptForSession", "deny": "decline"}[option]})
	}
	if s := strings.TrimSpace(text); option == "deny" && s != "" && r.turn != nil && r.turn.id != "" { // why, or what instead
		t.ask(r, "turn/steer", map[string]any{"threadId": t.thread, "expectedTurnId": r.turn.id, "input": words(s)}, nil)
	}
}
