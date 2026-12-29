package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/AIDevance/waykey-connectors/control"
)

// The commands of Codex's own window («/mcp», «/diff») live in that window: the app-server has the works, not the words.
// Here a word finds its work; one that is not here goes to Codex as it is written - it answers what it knows of it.

// commands - what the list of the host shows, besides the block's own actions.
func (c *codex) commands() []control.Command {
	return []control.Command{
		{ID: "status", Note: c.t("модель, папка, права, заполнение беседы, лимиты", "the model, the folder, the rights, how full it is, the limits")},
		{ID: "diff", Note: c.t("что изменено в папке и ещё не записано в Git", "what is changed in the folder and not committed to Git yet")},
		{ID: "init", Note: c.t("написать AGENTS.md - памятку о проекте для ИИ", "write AGENTS.md - the project's notes for an AI")},
		{ID: "goal", Hint: c.t("[цель | pause | resume | clear]", "[a goal | pause | resume | clear]"), Note: c.t("цель, к которой Codex идёт сам; без слов - какая сейчас", "a goal Codex works to by itself; with no words - the one now")},
		{ID: "rename", Hint: c.t("<название>", "<a name>"), Note: c.t("назвать беседу", "name the conversation")},
		{ID: "mcp", Note: c.t("подключённые серверы MCP и их инструменты", "the MCP servers and their tools")},
		{ID: "skills", Note: c.t("навыки", "the skills")},
		{ID: "plugins", Note: c.t("установленные плагины", "the plugins installed")},
		{ID: "apps", Note: c.t("подключённые приложения", "the apps connected")},
		{ID: "hooks", Note: c.t("обработчики событий", "the hooks")},
		{ID: "ps", Note: c.t("команды, которые работают в фоне", "the commands that run in the background")},
		{ID: "stop", Note: c.t("прекратить команды в фоне", "end the commands in the background")},
		{ID: "model", Note: c.t("какие есть модели; выбрать - в «Управлении»", "the models; one is chosen on «Control»")},
		{ID: "permissions", Note: c.t("какие права сейчас; выбрать - в «Управлении»", "the rights now; they are chosen on «Control»")},
	}
}

// raw - a command as it is written (t.mu held).
func (t *talk) raw(r *run, o order) {
	word, rest, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(o.text), "/"), " ")
	rest = strings.TrimSpace(rest)
	th := map[string]any{"threadId": t.thread}
	// tell - a question to the program; its answer in words is the command's
	tell := func(method string, params map[string]any, f func(b json.RawMessage) string) {
		t.turns(r, "")
		t.ask(r, method, params, func(m line) {
			if m.Error != nil {
				t.finish(r, control.From{How: control.Broken, Why: m.Error.Message})
				return
			}
			t.finish(r, control.From{How: control.Finished, Text: f(m.Result)})
		})
	}
	say := func(s string) {
		t.turns(r, "")
		t.finish(r, control.From{How: control.Finished, Text: s})
	}
	act := func(action string) { t.give(r, order{id: o.id, action: action, text: rest}) }
	switch strings.ToLower(word) {
	case "compact", "review", "clear", "context":
		act(strings.ToLower(word))
	case "new":
		act("clear")
	case "init":
		t.give(r, order{id: o.id, text: strings.TrimSpace("Write a file AGENTS.md in this folder: short notes for an AI that will work here - what the project is, how it is laid out, " +
			"how it is built and tested, its style and its rules. Read the project first. If the file is there already, only say so. Answer in the language of this conversation. " + rest)})
	case "status":
		s := t.chosen(r)
		head := []string{t.c.t("Модель: ", "The model: ") + s.Model, t.c.t("Усилие: ", "The effort: ") + s.Effort, t.c.t("Папка: ", "The folder: ") + t.folder,
			t.c.t("Права: ", "The rights: ") + t.c.right(t.rights)}
		tell("account/rateLimits/read", map[string]any{}, func(b json.RawMessage) string { return strings.Join(head, "\n") + "\n" + t.full(r, b) })
	case "diff":
		tell("command/exec", map[string]any{"command": []string{"git", "diff", "HEAD"}, "cwd": t.folder, "timeoutMs": 20000,
			"sandboxPolicy": map[string]any{"type": "readOnly"}}, func(b json.RawMessage) string {
			var x struct {
				Exit           int `json:"exitCode"`
				Stdout, Stderr string
			}
			_ = json.Unmarshal(b, &x)
			switch {
			case x.Exit != 0:
				return strings.TrimSpace(x.Stderr)
			case strings.TrimSpace(x.Stdout) == "":
				return t.c.t("Изменений нет", "Nothing is changed")
			}
			if r := []rune(x.Stdout); len(r) > 16000 {
				return string(r[:16000]) + "\n…"
			}
			return x.Stdout
		})
	case "goal":
		status := func(said string) func(json.RawMessage) string {
			return func(json.RawMessage) string { return said }
		}
		switch rest {
		case "":
			tell("thread/goal/get", th, func(b json.RawMessage) string {
				var x struct {
					Goal *struct{ Objective, Status string }
				}
				if _ = json.Unmarshal(b, &x); x.Goal == nil {
					return t.c.t("Цели нет. Задать: /goal и слова", "No goal. To set one: /goal and the words")
				}
				is := map[string]string{"active": t.c.t("идёт к ней", "on its way to it"), "paused": t.c.t("приостановлена, продолжить: /goal resume", "paused, to go on: /goal resume"),
					"blocked": t.c.t("не может идти дальше", "cannot go on"), "usageLimited": t.c.t("кончился лимит", "the limit is spent"),
					"budgetLimited": t.c.t("кончился предел токенов", "its tokens are spent"), "complete": t.c.t("достигнута", "reached")}[x.Goal.Status]
				if is == "" {
					is = x.Goal.Status
				}
				return x.Goal.Objective + "\n" + is
			})
		case "clear":
			tell("thread/goal/clear", th, status(t.c.t("Цель снята", "The goal is taken off")))
		case "pause":
			tell("thread/goal/set", map[string]any{"threadId": t.thread, "status": "paused", "origin": "user"}, status(t.c.t("Цель приостановлена", "The goal is paused")))
		case "resume":
			tell("thread/goal/set", map[string]any{"threadId": t.thread, "status": "active", "origin": "user"}, status(t.c.t("Идёт к цели дальше", "On its way again")))
		default:
			tell("thread/goal/set", map[string]any{"threadId": t.thread, "objective": rest, "status": "active", "origin": "user"}, status(
				t.c.t("Цель: ", "The goal: ")+rest+"\n"+t.c.t("Codex идёт к ней сам, ход за ходом. «Остановить» приостановит", "Codex goes to it by itself, turn after turn. «Stop» pauses it")))
		}
	case "rename":
		if rest == "" {
			say(t.c.t("Напишите название: /rename Название", "Write the name: /rename A name"))
			return
		}
		tell("thread/name/set", map[string]any{"threadId": t.thread, "name": rest}, func(json.RawMessage) string {
			return t.c.t("Беседа названа: ", "The conversation is named: ") + rest
		})
	case "mcp":
		tell("mcpServerStatus/list", map[string]any{"threadId": t.thread}, func(b json.RawMessage) string {
			var x struct {
				Data []struct {
					Name  string
					Tools map[string]any
					Bad   string `json:"toolsError"`
				}
			}
			_ = json.Unmarshal(b, &x)
			var out []string
			for _, s := range x.Data {
				l := s.Name + ": " + fmt.Sprintf(t.c.t("инструментов %d", "%d tools"), len(s.Tools))
				if s.Bad != "" {
					l += ", " + s.Bad
				}
				out = append(out, l)
			}
			return t.list(out, "Серверов MCP нет", "No MCP servers")
		})
	case "skills":
		tell("skills/list", map[string]any{"cwds": []string{t.folder}}, func(b json.RawMessage) string {
			var x struct {
				Data []struct {
					Skills []struct {
						Name, Description string
						Short             string `json:"shortDescription"`
						Enabled           bool
					}
				}
			}
			_ = json.Unmarshal(b, &x)
			var out []string
			for _, d := range x.Data {
				for _, s := range d.Skills {
					if s.Short == "" {
						s.Short = s.Description
					}
					if s.Enabled {
						out = append(out, s.Name+": "+cut(s.Short, 120))
					}
				}
			}
			return t.list(out, "Навыков нет", "No skills")
		})
	case "plugins":
		tell("plugin/installed", map[string]any{"cwds": []string{t.folder}}, func(b json.RawMessage) string {
			var x struct {
				Marketplaces []struct {
					Plugins []struct {
						Name, ID  string
						Installed bool
						Interface *struct {
							Name string `json:"displayName"`
						}
					}
				}
			}
			_ = json.Unmarshal(b, &x)
			var out []string
			for _, m := range x.Marketplaces {
				for _, p := range m.Plugins {
					if p.Interface != nil && p.Interface.Name != "" {
						p.Name = p.Interface.Name
					}
					if p.Name == "" {
						p.Name = p.ID
					}
					if p.Installed {
						out = append(out, p.Name)
					}
				}
			}
			return t.list(out, "Плагинов нет", "No plugins")
		})
	case "apps":
		tell("app/installed", map[string]any{"threadId": t.thread}, func(b json.RawMessage) string {
			var x struct {
				Apps []struct {
					ID      string
					Name    string `json:"runtimeName"`
					Enabled bool
				}
			}
			_ = json.Unmarshal(b, &x)
			var out []string
			for _, a := range x.Apps {
				if a.Name == "" {
					a.Name = a.ID
				}
				if a.Enabled {
					out = append(out, a.Name)
				}
			}
			return t.list(out, "Приложений нет", "No apps")
		})
	case "hooks":
		tell("hooks/list", map[string]any{"cwds": []string{t.folder}}, func(b json.RawMessage) string {
			var x struct {
				Data []struct {
					Hooks []struct {
						Event   string `json:"eventName"`
						Path    string `json:"sourcePath"`
						Enabled bool
					}
				}
			}
			_ = json.Unmarshal(b, &x)
			var out []string
			for _, d := range x.Data {
				for _, h := range d.Hooks {
					if h.Enabled {
						out = append(out, h.Event+": "+h.Path)
					}
				}
			}
			return t.list(out, "Обработчиков нет", "No hooks")
		})
	case "ps":
		tell("thread/backgroundTerminals/list", th, func(b json.RawMessage) string {
			var x struct{ Data []struct{ Command string } }
			_ = json.Unmarshal(b, &x)
			var out []string
			for _, p := range x.Data {
				out = append(out, p.Command)
			}
			return t.list(out, "В фоне ничего не работает", "Nothing runs in the background")
		})
	case "stop":
		tell("thread/backgroundTerminals/clean", th, func(json.RawMessage) string {
			return t.c.t("Команды в фоне прекращены", "The commands in the background are ended")
		})
	case "model":
		k := catalogue{}
		control.Kept(block, &k)
		var out []string
		for _, m := range k.Models {
			out = append(out, strings.TrimSuffix(m.Name.Name+": "+strings.Join(m.Efforts, ", "), ": "))
		}
		say(t.c.t("Сейчас: ", "Now: ") + t.chosen(r).Model + "\n" + strings.Join(out, "\n") + "\n" + t.c.t("Выбрать: «Управление» → «Модель»", "To choose: «Control» → «Model»"))
	case "permissions", "approvals":
		say(t.c.t("Сейчас: ", "Now: ") + t.c.right(t.rights) + "\n" + t.c.t("Выбрать: «Управление» → «Права»", "To choose: «Control» → «Rights»"))
	default:
		t.give(r, order{id: o.id, text: strings.TrimSpace(o.text)})
	}
}

// list - lines for a person, in the alphabet's order; none - so it is said.
func (t *talk) list(l []string, ru, en string) string {
	if len(l) == 0 {
		return t.c.t(ru, en)
	}
	slices.Sort(l)
	return strings.Join(l, "\n")
}

// right - the rights by their name for a person.
func (c *codex) right(id string) string {
	for _, n := range c.about(catalogue{}, "").Rights {
		if n.ID == id {
			return n.Name
		}
	}
	return c.about(catalogue{}, "").Rights[0].Name
}

func cut(s string, n int) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n])) + "…"
	}
	return s
}
