package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
	"github.com/AIDevance/waykey-connectors/control/proc"
)

// claude - the AI of this block.
type claude struct {
	exe string // "" - not on this computer

	mu   sync.Mutex
	lang string
	say  func(control.From) // About's
}

// find - the claude program: by PATH, or where its own installer puts it.
func find() string {
	if p := os.Getenv("WAYKEY_CLAUDE"); p != "" {
		return p
	}
	if p, err := exec.LookPath("claude"); err == nil {
		return p
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	p := filepath.Join(h, ".local", "bin", "claude")
	if runtime.GOOS == "windows" {
		p += ".exe"
	}
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

func (c *claude) t(ru, en string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lang == "ru" {
		return ru
	}
	return en
}

// catalogue - what the program itself told of its models, kept between the starts.
type catalogue struct {
	Exe     string          `json:"exe"` // the program it was read from: its size and date
	Version string          `json:"version"`
	Signed  bool            `json:"signed"`
	Models  []control.Model `json:"models"`
	// Commands - as the last conversation had them: with the person's own ones and those of the folder
	Commands []control.Command `json:"commands"`
}

// always - what every Claude Code takes, until it is asked.
var always = []control.Model{{Name: control.Name{ID: "opus", Name: "Opus"}, Efforts: efforts},
	{Name: control.Name{ID: "sonnet", Name: "Sonnet"}, Efforts: efforts},
	{Name: control.Name{ID: "haiku", Name: "Haiku"}, Efforts: efforts}}

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

func (c *claude) About(lang string, say func(control.From)) {
	c.mu.Lock()
	c.lang, c.say = lang, say
	c.mu.Unlock()
	if c.exe == "" {
		say(c.about(catalogue{}, c.t("Claude Code на этом компьютере не найден", "Claude Code is not found on this computer")))
		return
	}
	mark, k := control.Stamp(version, c.exe), catalogue{}
	control.Kept("claude-code", &k)
	if len(k.Models) == 0 {
		k.Models, k.Signed = always, true
	}
	say(c.about(k, c.unsigned(k)))
	if k.Exe != mark { // a new program: asked once, beside
		go func() {
			if n, err := ask(c.exe); err == nil {
				n.Exe = mark
				control.Keep("claude-code", n)
				say(c.about(n, c.unsigned(n)))
			}
		}()
	}
}

func (c *claude) unsigned(k catalogue) string {
	if k.Signed {
		return ""
	}
	return c.t("В Claude Code не выполнен вход: запустите claude в терминале и войдите",
		"Claude Code is not signed in: run claude in a terminal and sign in")
}

func (c *claude) about(k catalogue, why string) control.From {
	return control.From{Block: "claude-code", Version: version, AI: "Claude Code", AIVer: k.Version, Ready: why == "", Why: why,
		Models: k.Models, Tells: []string{control.TellsFull, control.TellsLimits}, Actions: []control.Name{
			{ID: "compact", Name: c.t("Сжать беседу", "Compact"), Note: c.t("можно написать, что сохранить", "you may say what to keep")},
			{ID: "clear", Name: c.t("Новая беседа", "New conversation")},
			{ID: "context", Name: c.t("Заполнение беседы", "How full it is")},
			{ID: control.Raw, Name: c.t("Своя команда", "Another command"), Note: c.t("как в Claude Code, например /usage", "as in Claude Code, such as /usage")}},
		Commands: k.Commands,
		Rights: []control.Name{
			{ID: "auto", Name: c.t("сам решает", "decides itself"), Note: c.t("спрашивает только об опасном", "asks about what is risky only")},
			{ID: "edit", Name: c.t("править файлы в папке", "edits files in the folder"), Note: c.t("об остальном спрашивает", "asks about the rest")},
			{ID: "ask", Name: c.t("спрашивать", "asks"), Note: c.t("о каждом изменении и команде", "about each change and command")}}}
}

// modes - the block's rights as the program's permission modes.
var modes = map[string]string{"": "auto", "auto": "auto", "edit": "acceptEdits", "ask": "default"}

// told - the program's answer to «initialize», the part this block reads. The rest holds the account: never logged.
type told struct {
	Models []struct {
		Value       string   `json:"value"`
		DisplayName string   `json:"displayName"`
		Description string   `json:"description"`
		Efforts     []string `json:"supportedEffortLevels"`
	} `json:"models"`
	Account  map[string]any `json:"account"`
	Commands []struct {
		Name string `json:"name"`
		Note string `json:"description"`
		Hint string `json:"argumentHint"`
	} `json:"commands"`
	Version string `json:"claude_code_version"`
}

func (t told) catalogue() catalogue {
	k := catalogue{Version: t.Version, Signed: len(t.Account) > 0}
	for _, m := range t.Models {
		if m.Value == "default" { // «the program's own choice» is an empty model in this language
			continue
		}
		k.Models = append(k.Models, control.Model{Name: control.Name{ID: m.Value, Name: m.DisplayName, Note: m.Description},
			Efforts: m.Efforts})
	}
	for _, m := range t.Commands {
		if strings.HasPrefix(m.Name, "_") || strings.HasPrefix(m.Note, "(removed)") || m.Name == "" { // not for people
			continue
		}
		note, _, _ := strings.Cut(strings.TrimSpace(m.Note), "\n")
		if r := []rune(note); len(r) > 160 {
			note = strings.TrimSpace(string(r[:160])) + "…"
		}
		k.Commands = append(k.Commands, control.Command{ID: m.Name, Hint: m.Hint, Note: note})
	}
	return k
}

// begun - a conversation's program has told its lists: they are the newest, and only there are the person's own commands and
// the folder's.
func (c *claude) begun(b json.RawMessage) {
	var t told
	if json.Unmarshal(b, &t) != nil || len(t.Models) == 0 {
		return
	}
	n, k := t.catalogue(), catalogue{}
	n.Exe = control.Stamp(version, c.exe)
	control.Kept("claude-code", &k)
	was, _ := json.Marshal(k)
	if now, _ := json.Marshal(n); string(now) == string(was) {
		return
	}
	control.Keep("claude-code", n)
	c.mu.Lock()
	say := c.say
	c.mu.Unlock()
	if say != nil {
		say(c.about(n, c.unsigned(n)))
	}
}

// called - a model as people know it: claude-haiku-5-5 is «Haiku 5.5». A name of another make stays as it is.
func called(id string) string {
	p := strings.Split(strings.TrimPrefix(id, "claude-"), "-")
	if !strings.HasPrefix(id, "claude-") || p[0] == "" {
		return id
	}
	name, ver := strings.ToUpper(p[0][:1])+p[0][1:], []string{}
	for _, n := range p[1:] {
		if len(n) > 2 || strings.Trim(n, "0123456789") != "" { // a date, «latest», «[1m]»
			break
		}
		ver = append(ver, n)
	}
	return strings.TrimSpace(name + " " + strings.Join(ver, "."))
}

// ask - the models, from the program itself: no settings, no hooks, no turn, so no tokens.
func ask(exe string) (catalogue, error) {
	cmd := exec.Command(exe, "-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--setting-sources", "", "--strict-mcp-config", "--no-session-persistence")
	cmd.Env, cmd.Dir = environ(os.Environ()), os.TempDir()
	got := make(chan told, 1)
	p, err := proc.Start(cmd, func(b []byte) {
		var m line
		if json.Unmarshal(b, &m) == nil && m.Type == "control_response" {
			var t told
			if json.Unmarshal(m.Response.Response, &t) == nil && len(t.Models) > 0 {
				select {
				case got <- t:
				default:
				}
			}
		}
	}, func(error) { close(got) })
	if err != nil {
		return catalogue{}, err
	}
	defer p.Finish(5 * time.Second)
	p.Put([]byte(`{"type":"control_request","request_id":"models","request":{"subtype":"initialize"}}`))
	select {
	case t, ok := <-got:
		if !ok {
			return catalogue{}, fmt.Errorf("claude: %s", p.Why())
		}
		return t.catalogue(), nil
	case <-time.After(2 * time.Minute):
		return catalogue{}, fmt.Errorf("claude: no answer")
	}
}

// environ - the program's environment: a host started from a Claude session holds that session's marks, and with them
// the new one would take itself for its child.
func environ(base []string) []string {
	child := false
	for _, kv := range base {
		if strings.HasPrefix(strings.ToUpper(kv), "CLAUDECODE=") {
			child = true
		}
	}
	var out []string
	for _, kv := range base {
		k, _, _ := strings.Cut(strings.ToUpper(kv), "=")
		if k == "CLAUDECODE" || strings.HasPrefix(k, "CLAUDE_") && k != "CLAUDE_CODE_GIT_BASH_PATH" && k != "CLAUDE_CODE_OAUTH_TOKEN" &&
			k != "CLAUDE_CONFIG_DIR" || child && strings.HasPrefix(k, "ANTHROPIC_") {
			continue
		}
		out = append(out, kv)
	}
	return out
}
