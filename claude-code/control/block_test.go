package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
)

// The program's stand-in is this test binary itself: real processes and pipes, so real time; it answers at once, and the
// block's own terms are shortened where a test needs them.
func TestMain(m *testing.M) {
	if os.Getenv("STANDIN") != "" {
		standin(os.Getenv("STANDIN"))
		return
	}
	os.Exit(m.Run())
}

// standin - claude as far as the block sees it; the shapes are of a real exchange with 2.1.345 (28.12.2026).
func standin(dir string) {
	args := strings.Join(os.Args[1:], " ")
	note := func(s string) {
		f, _ := os.OpenFile(filepath.Join(dir, "heard.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		fmt.Fprintln(f, s)
		f.Close()
	}
	note("args " + args)
	out := func(s string, a ...any) { fmt.Printf(s+"\n", a...) }
	_, resume, _ := strings.Cut(args, "--resume ")
	if strings.HasPrefix(resume, "gone") {
		fmt.Fprintln(os.Stderr, "No conversation found with session ID: gone")
		os.Exit(1)
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 8<<20)
	end := func(id, answer string) {
		out(`{"type":"result","subtype":"success","is_error":false,"result":%q,"session_id":"s","usage":{"input_tokens":6,"cache_creation_input_tokens":100,"cache_read_input_tokens":50,"output_tokens":7}}`, answer)
		out(`{"type":"command_lifecycle","command_uuid":"%s","state":"completed"}`, id)
	}
	turn := ""
	for sc.Scan() {
		var m struct {
			Type, UUID string
			ID         string `json:"request_id"`
			Request    map[string]any
			Response   struct {
				Response map[string]any
			}
			Message struct {
				Content []struct{ Text string }
			}
		}
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			note("bad " + err.Error())
			continue
		}
		switch m.Type {
		case "control_request":
			b, _ := json.Marshal(m.Request)
			note("request " + string(b))
			switch m.Request["subtype"] {
			case "initialize":
				out(`{"type":"control_response","response":{"subtype":"success","request_id":"%s","response":{"claude_code_version":"9.9","account":{"email":"x"},"models":[{"value":"default","displayName":"Default"},{"value":"opus","displayName":"Opus 5.5","supportedEffortLevels":["low","high"]},{"value":"haiku","displayName":"Haiku"}],"commands":[{"name":"usage","description":"Show it\nmore","argumentHint":"[x]"},{"name":"agents","description":"(removed) Ask Claude"},{"name":"__run","description":"inner"}]}}}`, m.ID)
				continue
			case "interrupt":
				if strings.Contains(turn, "deaf") {
					continue
				}
				out(`{"type":"control_response","response":{"subtype":"success","request_id":"%s","response":{}}}`, m.ID)
				out(`{"type":"result","subtype":"error_during_execution","is_error":true,"terminal_reason":"aborted_tools","usage":{}}`)
				continue
			case "get_context_usage":
				if turn == "" { // an older one
					out(`{"type":"control_response","response":{"subtype":"error","request_id":"%s","error":"Unsupported control request subtype"}}`, m.ID)
				} else {
					out(`{"type":"control_response","response":{"subtype":"success","request_id":"%s","response":{"totalTokens":35570,"maxTokens":600000,"percentage":5.9}}}`, m.ID)
				}
				continue
			case "set_model":
				if m.Request["model"] == "none" {
					out(`{"type":"control_response","response":{"subtype":"error","request_id":"%s","error":"Model 'none' not found"}}`, m.ID)
					continue
				}
			}
			out(`{"type":"control_response","response":{"subtype":"success","request_id":"%s","response":{}}}`, m.ID)
		case "control_response":
			b, _ := json.Marshal(m.Response.Response)
			note("answer " + string(b))
			if m.Response.Response["behavior"] == "deny" {
				end(turn, "went on without it")
				continue
			}
			out(`{"type":"user","message":{"role":"user","content":[{"tool_use_id":"t1","type":"tool_result","content":"ok"}]},"tool_result_meta":[{"id":"t1","permission_decision":{"decision":"accept"}}]}`)
			end(turn, "done")
		case "user":
			turn = m.UUID
			text := m.Message.Content[0].Text
			note("order " + text)
			if text == "known" {
				out(`{"type":"command_lifecycle","command_uuid":"%s","state":"completed"}`, m.UUID)
				continue
			}
			out(`{"type":"command_lifecycle","command_uuid":"%s","state":"started"}`, m.UUID)
			out(`{"type":"system","subtype":"init","session_id":"%s","model":"claude-opus-5-5"}`, map[bool]string{true: "after-clear", false: ""}[text == "/clear"])
			out(`{"type":"user","message":{"role":"user","content":[]},"uuid":"%s","isReplay":true}`, m.UUID)
			tool := `{"type":"assistant","message":{"model":"claude-haiku-5-5","content":[{"type":"text","text":"I will look"},{"type":"tool_use","id":"t1","name":"%s","input":%s}]}}`
			switch text {
			case "run":
				out(tool, "Bash", `{"command":"npm test","description":"Run the tests"}`)
				out(`{"type":"control_request","request_id":"q1","request":{"subtype":"can_use_tool","tool_name":"Bash","input":{"command":"npm test"},"tool_use_id":"t1","permission_suggestions":[{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"npm test"}],"behavior":"allow","destination":"localSettings"},{"type":"setMode","mode":"acceptEdits","destination":"session"}]}}`)
			case "wait", "waits": // Waykey's own waiting; the same with something behind it
				c := os.Getenv("LOCALAPPDATA") + `\Waykey\waykey.exe wait --known`
				if text == "waits" {
					c += "; rm x"
				}
				in, _ := json.Marshal(map[string]string{"command": c})
				out(`{"type":"control_request","request_id":"q1","request":{"subtype":"can_use_tool","tool_name":"Bash","input":%s,"tool_use_id":"t1"}}`, in)
			case "choose":
				out(`{"type":"control_request","request_id":"q2","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","tool_use_id":"t1","input":{"questions":[{"question":"Tea or coffee?","options":[{"label":"Tea"},{"label":"Coffee"}]},{"question":"Milk?","options":[{"label":"Yes"},{"label":"No"}]}]}}}`)
			case "/compact keep the plan": // taken up again, it ends with what was said before
				out(`{"type":"system","subtype":"compact_boundary","compact_metadata":{"trigger":"manual"}}`)
				end(m.UUID, "an old answer")
			case "behind": // a command it leaves to go on by itself; the first one is an ordinary one
				out(`{"type":"system","subtype":"task_started","task_id":"b1","is_backgrounded":false}`)
				out(`{"type":"system","subtype":"task_notification","task_id":"b1","status":"completed"}`)
				out(`{"type":"system","subtype":"task_started","task_id":"b2","is_backgrounded":true}`)
				end(m.UUID, "it goes")
				out(`{"type":"system","subtype":"task_notification","task_id":"b2","status":"completed"}`)
			case "write":
				out(`{"type":"stream_event","event":{"type":"message_start"},"parent_tool_use_id":null}`)
				out(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"hm"}},"parent_tool_use_id":null}`)
				out(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":"a helper's"}},"parent_tool_use_id":"t9"}`)
				for _, d := range []string{"Once ", "upon"} {
					out(`{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"text_delta","text":%q}},"parent_tool_use_id":null}`, d)
				}
				out(`{"type":"assistant","message":{"model":"claude-haiku-5-5","content":[{"type":"text","text":"Once upon"}]}}`)
				out(`{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","resetsAt":1798539600,"rateLimitType":"five_hour","unifiedWindows":{"seven_day":{"utilization":0.42,"resetsAt":1798783200},"five_hour":{"utilization":0.035,"resetsAt":1798539600}}}}`)
				end(m.UUID, "Once upon")
			case "slow", "deaf":
				turn = text
				out(tool, "Bash", `{"command":"sleep 99"}`)
			case "die by words":
				fmt.Println("API Error: no way out")
				os.Exit(1)
			case "die":
				out(tool, "Read", `{"file_path":"a.txt"}`)
				fmt.Fprintln(os.Stderr, "out of memory")
				os.Exit(9)
			case "limit":
				out(`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected"}}`)
				out(`{"type":"assistant","error":"rate_limit","message":{"model":"<synthetic>","content":[{"type":"text","text":"You've hit your limit"}]}}`)
				out(`{"type":"result","subtype":"success","is_error":true,"result":"You've hit your limit","usage":{}}`)
			default:
				out(`{"type":"assistant","message":{"model":"claude-haiku-5-5","content":[{"type":"text","text":"hello"}]}}`)
				end(m.UUID, "hello")
			}
		}
	}
}

// bench - a conversation with the stand-in.
type bench struct {
	*testing.T
	dir  string
	c    *claude
	talk control.Talk
	said chan control.From
	use  chan control.From // «usage»: told beside the turns, whenever it is known
}

// used - the usage told next.
func (b *bench) used() control.From {
	b.Helper()
	select {
	case f := <-b.use:
		return f
	case <-time.After(30 * time.Second):
		b.Fatal("no usage told")
	}
	panic("")
}

func open(t *testing.T, o control.To) *bench {
	b := &bench{T: t, dir: t.TempDir(), said: make(chan control.From, 200), use: make(chan control.From, 200)}
	t.Setenv("STANDIN", b.dir)
	t.Setenv("WAYKEY_CONTROL_DATA", b.dir)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b.c = &claude{exe: exe}
	if o.Folder == "" {
		o.Folder = b.dir
	}
	if b.talk, err = b.c.Open(o, func(f control.From) {
		if f.T == control.Usage {
			b.use <- f
			return
		}
		b.said <- f
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.talk.Close() })
	return b
}

// want - the next word is this one («t state how kind»); others in between are an error.
func (b *bench) want(what string) control.From {
	b.Helper()
	select {
	case f := <-b.said:
		if got := strings.Join(strings.Fields(f.T+" "+f.State+" "+f.How+" "+f.Kind), " "); got != what {
			b.Fatalf("said «%s», wanted «%s»: %+v", got, what, f)
		}
		return f
	case <-time.After(30 * time.Second):
		b.Fatalf("nothing said, wanted «%s»", what)
	}
	panic("")
}

func (b *bench) heard() string {
	s, _ := os.ReadFile(filepath.Join(b.dir, "heard.txt"))
	return string(s)
}

func TestATurnWithAPermission(t *testing.T) {
	b := open(t, control.To{Model: "opus", Effort: "high", Rights: "ask"})
	b.talk.Order("u1", "", "run") // given before the program is ready
	b.want("chat starting")
	if f := b.want("chat ready"); f.Resume == "" {
		t.Fatal("no name to go on by")
	}
	if f := b.want("begin"); f.ID != "u1" {
		t.Fatal(f)
	}
	if f := b.want("taken"); f.ID != "u1" {
		t.Fatal(f)
	}
	b.want("say")
	if f := b.want("act going run"); f.Title != "Run the tests" || f.Text != "npm test" {
		t.Fatal(f)
	}
	q := b.want("ask permission")
	if len(q.Options) != 3 || q.Options[1].ID != "chat" {
		t.Fatalf("the choices: %+v", q.Options)
	}
	b.talk.Answer(q.ID, "chat", "")
	b.want("act ok run")
	f := b.want("end finished")
	if f.ID != "u1" || f.Text != "done" || f.Model != "Haiku 5.5" || *f.Tokens != (control.Tokens{In: 106, Out: 7, Cache: 50}) {
		t.Fatalf("%+v %+v", f, f.Tokens)
	}
	h := b.heard()
	for _, w := range []string{"--permission-mode default", "--model opus", "--effort high", "--session-id", `"destination":"session"`} {
		if !strings.Contains(h, w) {
			t.Errorf("the program did not hear «%s»:\n%s", w, h)
		}
	}
	if strings.Contains(h, "localSettings") || strings.Contains(h, "setMode") {
		t.Errorf("more allowed than asked:\n%s", h)
	}
	b.talk.Order("u2", "", "run")
	for range 4 {
		<-b.said
	}
	b.talk.Answer(b.want("ask permission").ID, "deny", "")
	b.want("act refused run")
	b.want("end finished")
}

// The owner 29.12.2026 («Согласен»): the AI asks before it sends in Waykey, not to look nor to wait for an answer.
func TestLookingInWaykeyIsNotAsked(t *testing.T) {
	b := open(t, control.To{Rights: "ask"})
	b.want("chat starting")
	b.want("chat ready")
	h := b.heard()
	if !strings.Contains(h, "mcp__waykey__waykey_contacts") || strings.Contains(h, "mcp__waykey__waykey_send") {
		t.Fatalf("allowed: %s", h)
	}
	b.talk.Order("u1", "", "wait")
	b.want("begin")
	b.want("taken")
	b.want("end finished")
	b.talk.Order("u2", "", "waits")
	b.want("begin")
	b.want("taken")
	b.talk.Answer(b.want("ask permission").ID, "deny", "")
	b.want("end finished")
}

func TestStepsInPlainWords(t *testing.T) {
	home, _ := os.UserHomeDir()
	k := &talk{c: &claude{}, folder: filepath.Join(home, "work")}
	path := func(p ...string) string {
		b, _ := json.Marshal(map[string]string{"file_path": filepath.Join(p...)})
		return string(b)
	}
	for _, x := range [][3]string{
		{"Read", path(home, "work", "a.txt"), "a.txt"}, {"Read", path(home, "other", "a.txt"), "~" + string(filepath.Separator) + filepath.Join("other", "a.txt")},
		{"Read", path(home, "x", "tasks", "b1.output"), "a background job's output"}, {"ToolSearch", `{"query":"x"}`, "looking for a tool"},
		{"Skill", `{"skill":"pdf"}`, "reading its instructions «pdf»"}, {"Glob", `{"pattern":"**/*"}`, "the files of the folder"},
		{"Glob", `{"pattern":"**/*.go"}`, "**/*.go"},
		{"mcp__waykey__waykey_send", `{"to":"TJND-MWRW","text":"Hi"}`, "a message in Waykey: TJND-MWRW"},
	} {
		if f := k.act(x[0], json.RawMessage(x[1])); f.Title != x[2] {
			t.Errorf("%s %s: %q", x[0], x[1], f.Title)
		}
	}
}

// The words as they are written, and what is spent.
func TestTheWordsAndTheUsage(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat starting")
	b.want("chat ready")
	b.talk.Order("u1", "", "write")
	b.want("begin")
	b.want("taken")
	if f := b.want("part"); f.Text != "Once " {
		t.Fatal(f)
	}
	if f := b.want("part"); f.Text != "upon" {
		t.Fatal(f)
	}
	if f := b.want("say"); f.Text != "Once upon" {
		t.Fatal(f)
	}
	b.want("end finished")
	if f := b.used(); len(f.Limits) != 2 || f.Limits[0] != (control.Quota{ID: "five_hour", Name: "5 hours", Used: 4, Renew: 1798539600}) || f.Limits[1].Used != 42 {
		t.Fatalf("%+v", f.Limits)
	}
	if f := b.used(); f.Full == nil || *f.Full != 6 || f.Limits != nil {
		t.Fatalf("%+v", f)
	}
}

func TestTheAIsQuestions(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat starting")
	b.want("chat ready")
	b.talk.Order("u1", "", "choose")
	b.want("begin")
	b.want("taken")
	q := b.want("ask choice")
	b.talk.Answer(q.ID, "Tea", "")
	if q = b.want("ask choice"); q.Title != "Milk?" {
		t.Fatal(q)
	}
	b.talk.Answer(q.ID, "", "a little") // his own words
	b.want("end finished")
	if h := b.heard(); !strings.Contains(h, `"Tea or coffee?":"Tea"`) || !strings.Contains(h, `"Milk?":"a little"`) {
		t.Fatal(h)
	}
}

func TestStop(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat starting")
	b.want("chat ready")
	for _, how := range []string{"slow", "deaf"} { // the deaf one is ended by force, the conversation goes on
		if how == "deaf" {
			stopTerm = 200 * time.Millisecond
			defer func() { stopTerm = 10 * time.Second }()
		}
		b.talk.Order("u-"+how, "", how)
		if how == "slow" {
			b.talk.Stop() // before the program has begun: not lost
			b.want("begin")
			b.want("taken")
			b.want("say")
			b.want("act going run")
			b.want("act failed run")
			b.want("end stopped")
			b.talk.Order("u-"+how, "", how)
		}
		b.want("begin")
		b.want("taken")
		b.want("say")
		b.want("act going run")
		b.talk.Stop()
		b.talk.Stop() // twice is once
		b.want("act failed run")
		if f := b.want("end stopped"); f.ID != "u-"+how || f.Why != "" {
			t.Fatal(f)
		}
	}
	if f := b.want("chat closed"); f.Resume == "" {
		t.Fatal(f)
	}
	b.talk.Order("u3", "", "hi")
	b.want("chat starting")
	b.want("chat ready")
	b.want("begin")
	b.want("taken")
	b.want("say")
	b.want("end finished")
	if !strings.Contains(b.heard(), "--resume") {
		t.Fatal("the conversation did not go on:\n" + b.heard())
	}
}

func TestTheProgramFalls(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat starting")
	b.want("chat ready")
	b.talk.Order("u1", "", "die")
	b.want("begin")
	b.want("taken")
	b.want("say")
	b.want("act going read")
	b.want("act failed read")
	if f := b.want("end broken"); f.ID != "u1" || !strings.HasPrefix(f.Why, "out of memory") {
		t.Fatal(f)
	}
	b.want("chat closed")
	b.talk.Order("u2", "", "die by words") // nothing on its error output: its last plain line says why
	b.want("chat starting")
	b.want("chat ready")
	b.want("begin")
	b.want("taken")
	if f := b.want("end broken"); f.Why != "API Error: no way out" {
		t.Fatal(f)
	}
}

func TestLimitKnownAndClear(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat starting")
	b.want("chat ready")
	b.talk.Order("u1", "", "limit")
	b.want("begin")
	b.want("taken")
	if f := b.want("end limit"); !strings.Contains(f.Why, "limit") {
		t.Fatal(f)
	}
	b.talk.Order("u2", "", "known")
	if f := b.want("known"); f.ID != "u2" {
		t.Fatal(f)
	}
	b.talk.Order("u3", "clear", "")
	b.want("begin")
	if f := b.want("chat ready"); f.Resume != "after-clear" {
		t.Fatal("the new conversation's name is not told: ", f)
	}
}

func TestWorksInTheBackground(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat starting")
	b.want("chat ready")
	b.talk.Order("u1", "", "behind")
	b.want("begin")
	b.want("taken")
	if f := b.want("chat ready"); f.Busy != 1 {
		t.Fatal(f)
	}
	b.want("end finished")
	if f := b.want("chat ready"); f.Busy != 0 {
		t.Fatal(f)
	}
	b.talk.Order("u2", control.Raw, " usage now") // a command as the program takes it
	b.want("begin")
	b.want("taken")
	b.want("say")
	b.want("end finished")
	b.talk.Order("u3", "compact", "keep the plan")
	b.want("begin")
	b.want("taken")
	if f := b.want("end finished"); f.Text != "" {
		t.Fatal("an answer of before told again: ", f.Text)
	}
	if h := b.heard(); !strings.Contains(h, "order /usage now") || !strings.Contains(h, "order /compact keep the plan") {
		t.Fatal(h)
	}
}

func TestAConversationTheAINoLongerHas(t *testing.T) {
	b := open(t, control.To{Resume: "gone"})
	b.want("chat starting")
	if f := b.want("chat lost"); f.Resume != "" {
		t.Fatal(f)
	}
}

func TestSet(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat starting")
	b.want("chat ready")
	b.talk.Set("haiku", "low", "edit")
	if f := b.want("done"); f.When != control.Now || f.Why != "" {
		t.Fatal(f)
	}
	b.talk.Set("none", "", "")
	if f := b.want("done"); !strings.Contains(f.Why, "not found") {
		t.Fatal(f)
	}
	if h := b.heard(); !strings.Contains(h, `"effortLevel":"low"`) || !strings.Contains(h, `"mode":"acceptEdits"`) {
		t.Fatal(h)
	}
}

func TestAboutAsksANewProgramOnce(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("STANDIN", dir)
	t.Setenv("WAYKEY_CONTROL_DATA", dir)
	exe, _ := os.Executable()
	said := make(chan control.From, 4)
	(&claude{exe: exe}).About("ru", func(f control.From) { said <- f })
	if f := <-said; !f.Ready || len(f.Models) != 3 || f.Rights[0].Name != "сам решает" {
		t.Fatalf("at once: %+v", f)
	}
	if f := <-said; f.AIVer != "9.9" || len(f.Models) != 2 || f.Models[0].Name.Name != "Opus 5.5" || len(f.Models[1].Efforts) != 0 ||
		len(f.Commands) != 1 || f.Commands[0] != (control.Command{ID: "usage", Hint: "[x]", Note: "Show it"}) {
		t.Fatalf("from the program: %+v", f)
	}
	(&claude{exe: exe}).About("en", func(f control.From) { said <- f })
	if f := <-said; f.AIVer != "9.9" || f.Rights[0].Name != "decides itself" {
		t.Fatalf("kept: %+v", f)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "heard.txt")); strings.Count(string(b), "args") != 1 {
		t.Fatalf("asked again:\n%s", b)
	}
	c := &claude{exe: exe, lang: "en", say: func(f control.From) { said <- f }}
	c.begun([]byte(`{"models":[{"value":"opus","displayName":"Opus 5.6"}],"commands":[{"name":"mine","description":"of this folder"}]}`))
	if f := <-said; len(f.Commands) != 1 || f.Commands[0].ID != "mine" || f.Models[0].Name.Name != "Opus 5.6" { // a conversation's own list is the newest
		t.Fatalf("%+v", f)
	}
}

func TestEnvironment(t *testing.T) {
	got := strings.Join(environ([]string{"PATH=x", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=a", "claude_code_git_bash_path=b",
		"CLAUDE_CODE_OAUTH_TOKEN=c", "ANTHROPIC_BASE_URL=d", "HTTPS_PROXY=e"}), " ")
	if got != "PATH=x claude_code_git_bash_path=b CLAUDE_CODE_OAUTH_TOKEN=c HTTPS_PROXY=e" {
		t.Fatal(got)
	}
	if got = strings.Join(environ([]string{"ANTHROPIC_API_KEY=k"}), " "); got != "ANTHROPIC_API_KEY=k" { // the person's own
		t.Fatal(got)
	}
}

func TestModelsAreCalledAsPeopleKnowThem(t *testing.T) {
	for id, want := range map[string]string{"claude-haiku-5-5": "Haiku 5.5", "claude-opus-5": "Opus 5", "claude-sonnet-4-5-20250929": "Sonnet 4.5",
		"claude-": "claude-", "gpt-x": "gpt-x", "": "", "claude-fable-latest": "Fable"} {
		if got := called(id); got != want {
			t.Errorf("%q is «%s», wanted «%s»", id, got, want)
		}
	}
}

func TestHowFullInAFewLines(t *testing.T) {
	in := "## Context Usage\n\n**Model:** claude-haiku-5-5  \n**Tokens:** 43.6k / 600k (7%)\n\n### Estimated usage by category\n\n| Category | Tokens | Percentage |\n" +
		"|----------|--------|------------|\n| System prompt | 3.5k | 0.6% |\n| Messages | 12.6k | 2.1% |\n\n### MCP Tools\n\n| Tool | Server | Tokens |\n|--|--|--|\n| a | b | 243 |\n"
	if got := full(in); got != "43.6k / 600k (7%)\n\nSystem prompt - 3.5k (0.6%)\nMessages - 12.6k (2.1%)" {
		t.Fatal(got)
	}
	for _, s := range []string{"## Context Usage in another form", "any answer | with | bars"} {
		if full(s) != s {
			t.Fatal(full(s))
		}
	}
}
