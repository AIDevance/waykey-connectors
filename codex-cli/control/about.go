package main

import (
	"encoding/json"
	"errors"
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

const block = "codex-cli"

// codex - the AI of this block.
type codex struct {
	exe string // "" - not on this computer

	mu   sync.Mutex
	lang string
}

// find - the codex program itself: npm's «codex» on Windows is a script before it, and a script would hold its pipes.
func find() string {
	if p := os.Getenv("WAYKEY_CODEX"); p != "" {
		return p
	}
	p, err := exec.LookPath("codex")
	if err != nil {
		return ""
	}
	if runtime.GOOS != "windows" || strings.EqualFold(filepath.Ext(p), ".exe") {
		return p
	}
	pkg := filepath.Join(filepath.Dir(p), "node_modules", "@openai", "codex")
	for _, in := range []string{filepath.Join("node_modules", "@openai", "codex-win32-*"), ""} {
		for _, dir := range []string{"bin", "codex"} {
			if fs, _ := filepath.Glob(filepath.Join(pkg, in, "vendor", "*", dir, "codex.exe")); len(fs) > 0 {
				return fs[0]
			}
		}
	}
	return p
}

func (c *codex) t(ru, en string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lang == "ru" {
		return ru
	}
	return en
}

// catalogue - what the program itself told of its models, kept between the starts.
type catalogue struct {
	Exe     string          `json:"exe"` // the program it was read from
	Version string          `json:"version"`
	Signed  bool            `json:"signed"`
	Models  []control.Model `json:"models"`
}

// About - with the list kept at once; the program is asked beside each time: its list is the account's, not only the
// program's (a new model comes without a new Codex).
func (c *codex) About(lang string, say func(control.From)) {
	c.mu.Lock()
	c.lang = lang
	c.mu.Unlock()
	if c.exe == "" {
		say(c.about(catalogue{}, c.t("Codex CLI на этом компьютере не найден", "The Codex CLI is not found on this computer")))
		return
	}
	k := catalogue{Signed: true}
	if control.Kept(block, &k) {
		say(c.about(k, c.unsigned(k)))
	} else {
		say(c.about(k, ""))
	}
	go func() {
		n, err := ask(c.exe)
		if err != nil {
			return
		}
		n.Exe = control.Stamp(version, c.exe)
		control.Keep(block, n)
		say(c.about(n, c.unsigned(n)))
	}()
}

func (c *codex) unsigned(k catalogue) string {
	if k.Signed {
		return ""
	}
	return c.t("В Codex не выполнен вход: запустите codex login в терминале и войдите",
		"Codex is not signed in: run codex login in a terminal and sign in")
}

func (c *codex) about(k catalogue, why string) control.From {
	return control.From{Block: block, Version: version, AI: "Codex CLI", AIVer: k.Version, Ready: why == "", Why: why,
		Models: k.Models, Tells: []string{control.TellsFull, control.TellsLimits}, Actions: []control.Name{
			{ID: "compact", Name: c.t("Сжать беседу", "Compact")},
			{ID: "clear", Name: c.t("Новая беседа", "New conversation")},
			{ID: "context", Name: c.t("Заполнение и лимиты", "How full it is, the limits")},
			{ID: "review", Name: c.t("Проверить изменения", "Review the changes"),
				Note: c.t("ещё не записанные в Git; можно написать, на что смотреть", "not committed to Git yet; you may say what to look at")},
			{ID: control.Raw, Name: c.t("Своя команда", "Another command"), Note: c.t("как в Codex, например /mcp", "as in Codex, such as /mcp")}},
		Commands: c.commands(),
		Rights: []control.Name{
			{ID: "auto", Name: c.t("сам решает в папке", "decides itself in the folder"),
				Note: c.t("спрашивает, когда нужно выйти из папки или в интернет", "asks when it needs to leave the folder or go online")},
			{ID: "ask", Name: c.t("спрашивать", "asks"), Note: c.t("о каждом изменении и команде", "about each change and command")}}}
}

// policies - the block's rights as Codex's approval policy; both write in the conversation's folder only. (Not a
// read-only sandbox for «ask»: a command the owner allowed would still be refused its write there, measured 29.12.)
var policies = map[string]string{"": "on-request", "auto": "on-request", "ask": "untrusted"}

// args - the desktop app's own settings, shared with the CLI, are put aside where they stop a server started by another
// program: an elevated sandbox runs no command at all, the app's plugins are fetched by git at each start.
var args = []string{"-c", `windows.sandbox="unelevated"`, "--disable", "plugins", "app-server"}

// hello - the first request of every app-server.
func hello() map[string]any {
	return map[string]any{"clientInfo": map[string]any{"name": "waykey", "title": "Waykey", "version": version},
		"capabilities": map[string]any{"experimentalApi": true}}
}

type told struct {
	Data []struct {
		ID      string `json:"id"`
		Name    string `json:"displayName"`
		About   string `json:"description"`
		Hidden  bool   `json:"hidden"`
		Efforts []struct {
			Effort string `json:"reasoningEffort"`
		} `json:"supportedReasoningEfforts"`
	} `json:"data"`
}

func (t told) models() (ms []control.Model) {
	for _, m := range t.Data {
		if m.Hidden {
			continue
		}
		n := control.Model{Name: control.Name{ID: m.ID, Name: m.Name, Note: m.About}}
		for _, e := range m.Efforts {
			n.Efforts = append(n.Efforts, e.Effort)
		}
		ms = append(ms, n)
	}
	return ms
}

// ask - the models and whether it is signed in, from the program itself: no turn, so no tokens.
func ask(exe string) (k catalogue, err error) {
	cmd := exec.Command(exe, args...)
	cmd.Dir = os.TempDir()
	got := make(chan line, 8)
	p, err := proc.Start(cmd, func(b []byte) {
		var m line
		if json.Unmarshal(b, &m) == nil && m.Method == "" {
			select {
			case got <- m:
			default:
			}
		}
	}, func(error) { close(got) })
	if err != nil {
		return k, err
	}
	defer p.Kill()
	for i, q := range []map[string]any{{"method": "initialize", "params": hello()}, {"method": "account/read", "params": map[string]any{}},
		{"method": "model/list", "params": map[string]any{}}} {
		q["id"] = i
		b, _ := json.Marshal(q)
		p.Put(b)
		if i == 0 {
			p.Put([]byte(`{"method":"initialized"}`))
		}
	}
	end := time.After(2 * time.Minute)
	for left := 3; left > 0; left-- {
		select {
		case m, ok := <-got:
			if !ok {
				return k, errors.New(p.Why())
			}
			if m.Error != nil {
				return k, errors.New(m.Error.Message)
			}
			switch string(m.ID) {
			case "0":
				var h struct {
					Agent string `json:"userAgent"`
				}
				_ = json.Unmarshal(m.Result, &h)
				if _, v, ok := strings.Cut(h.Agent, "/"); ok {
					k.Version, _, _ = strings.Cut(v, " ")
				}
			case "1":
				var a struct {
					Account *struct{} `json:"account"`
					Needed  bool      `json:"requiresOpenaiAuth"`
				}
				_ = json.Unmarshal(m.Result, &a)
				k.Signed = a.Account != nil || !a.Needed
			case "2":
				var t told
				_ = json.Unmarshal(m.Result, &t)
				k.Models = t.models()
			}
		case <-end:
			return k, errors.New("codex did not answer")
		}
	}
	return k, nil
}
