package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
)

// The stand-in: this test binary as «codex app-server», its lines as the real 0.157.0 said them on 29.12. A real program
// over real pipes, so real time; it answers at once.
func TestMain(m *testing.M) {
	if os.Getenv("STANDIN") == "" {
		os.Exit(m.Run())
	}
	standin()
}

func standin() {
	out := func(f string, a ...any) { fmt.Printf(f+"\n", a...) }
	thread, turn, n, runs := "th-1", "", 0, ""
	item := func(when, body string) {
		out(`{"method":"item/%s","params":{"threadId":"%s","turnId":"%s","item":%s}}`, when, thread, turn, body)
	}
	over := func(status, e string) {
		out(`{"method":"turn/completed","params":{"threadId":"%s","turn":{"id":"%s","status":"%s","error":%s}}}`, thread, turn, status, e)
	}
	begin := func(id json.RawMessage) {
		n++
		turn = fmt.Sprint("tu-", n)
		out(`{"id":%s,"result":{"turn":{"id":"%s"}}}`, id, turn)
		out(`{"method":"turn/started","params":{"threadId":"%s","turn":{"id":"%s","status":"inProgress"}}}`, thread, turn)
	}
	goal, status := "", ""
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 4<<20)
	for sc.Scan() {
		var m struct {
			line
			Params struct {
				Thread   string `json:"threadId"`
				Turn     string `json:"turnId"`
				Process  string `json:"processId"`
				Client   string `json:"clientUserMessageId"`
				Model    string `json:"model"`
				Effort   string `json:"effort"`
				Approval string `json:"approvalPolicy"`
				Goal     string `json:"objective"`
				Status   string `json:"status"`
				Input    []struct{ Text string }
			} `json:"params"`
		}
		_ = json.Unmarshal(sc.Bytes(), &m)
		fmt.Fprintln(os.Stderr) // its error output is not its answer
		switch p := m.Params; m.Method {
		case "initialize":
			out(`{"id":%s,"result":{"userAgent":"waykey/0.157.0 (Windows)"}}`, m.ID)
		case "account/read":
			out(`{"id":%s,"result":{"account":{"type":"chatgpt","email":"x"},"requiresOpenaiAuth":true}}`, m.ID)
		case "model/list":
			out(`{"id":%s,"result":{"data":[{"id":"gpt-6-luna","displayName":"GPT-6-Luna","description":"fast","supportedReasoningEfforts":[{"reasoningEffort":"low"},{"reasoningEffort":"high"}]},{"id":"x","displayName":"X","hidden":true}]}}`, m.ID)
		case "config/read":
			out(`{"id":%s,"result":{"config":{"model":"own-model","model_reasoning_effort":"high"}}}`, m.ID)
		case "thread/resume":
			if p.Thread == "gone" {
				out(`{"id":%s,"error":{"code":-32600,"message":"no rollout found for thread id gone"}}`, m.ID)
				continue
			}
			thread = p.Thread
			out(`{"id":%s,"result":{"thread":{"id":"%s"}}}`, m.ID, thread)
			out(`{"method":"thread/tokenUsage/updated","params":{"threadId":"%s","turnId":"old","tokenUsage":{"total":{"inputTokens":1000,"cachedInputTokens":400,"outputTokens":50},"last":{"totalTokens":60000},"modelContextWindow":200000}}}`, thread)
		case "thread/start":
			if n > 0 {
				thread = "th-2"
			}
			out(`{"id":%s,"result":{"thread":{"id":"%s"}}}`, m.ID, thread)
		case "account/rateLimits/read":
			out(`{"id":%s,"result":{"rateLimits":{"primary":{"usedPercent":7,"windowDurationMins":300},"secondary":{"usedPercent":31,"windowDurationMins":10080}}}}`, m.ID)
		case "thread/compact/start":
			out(`{"id":%s,"result":{}}`, m.ID)
			begin(json.RawMessage("null"))
			item("started", `{"type":"contextCompaction","id":"c"}`)
			item("completed", `{"type":"contextCompaction","id":"c"}`)
			over("completed", "null")
		case "review/start": // it begins under another id than it was answered with, and ends under the answered one
			n++
			turn = fmt.Sprint("tu-", n)
			out(`{"id":%s,"result":{"reviewThreadId":"%s","turn":{"id":"%s"}}}`, m.ID, thread, turn)
			out(`{"method":"turn/started","params":{"threadId":"%s","turn":{"id":"inner","status":"inProgress"}}}`, thread)
			if n > 2 {
				continue // until it is stopped
			}
			item("completed", `{"type":"exitedReviewMode","id":"x","review":"a bug in line 1"}`)
			item("completed", `{"type":"agentMessage","id":"m","text":"a bug in line 1"}`)
			over("completed", "null")
		case "turn/interrupt":
			if m.Params.Turn != turn {
				out(`{"id":%s,"error":{"code":-32600,"message":"no active turn to interrupt"}}`, m.ID)
				continue
			}
			out(`{"id":%s,"result":{}}`, m.ID)
			over("interrupted", "null")
			if status == "active" { // to its goal by itself, turn after turn
				begin(json.RawMessage("null"))
			}
		case "thread/backgroundTerminals/list":
			if runs == "old" {
				out(`{"id":%s,"error":{"code":-32600,"message":"unknown method"}}`, m.ID)
				continue
			}
			out(`{"id":%s,"result":{"data":[%s],"nextCursor":null}}`, m.ID, runs)
			if strings.Contains(runs, `"p2"`) { // it ends by itself, after its turn
				runs = ""
				item("completed", `{"type":"commandExecution","id":"p2","command":"serve","status":"completed","exitCode":0}`)
			}
		case "thread/backgroundTerminals/terminate":
			runs = ""
			out(`{"id":%s,"result":{"terminated":true}}`, m.ID)
			item("completed", fmt.Sprintf(`{"type":"agentMessage","id":"m","text":"ended %s"}`, p.Process)) // the turn is over: said only while it is not
			item("completed", `{"type":"commandExecution","id":"p1","command":"serve","status":"failed"}`)
		case "turn/start":
			text := p.Input[0].Text
			if text == "refuse" {
				out(`{"id":%s,"error":{"code":-32600,"message":"model none does not exist"}}`, m.ID)
				continue
			}
			begin(m.ID)
			item("started", fmt.Sprintf(`{"type":"userMessage","id":"u","clientId":"%s"}`, p.Client))
			item("completed", `{"type":"userMessage","id":"u"}`)
			out(`{"method":"item/started","params":{"threadId":"helper","turnId":"h","item":{"type":"commandExecution","id":"z","command":"not ours"}}}`)
			switch text {
			case "hold", "slow":
			case "write":
				out(`{"method":"account/rateLimits/updated","params":{"rateLimits":{"limitId":"codex","primary":{"usedPercent":9,"windowDurationMins":300,"resetsAt":1798539600}}}}`)
				out(`{"method":"account/rateLimits/updated","params":{"rateLimits":{"limitId":"another","primary":{"usedPercent":99,"windowDurationMins":300}}}}`)
				out(`{"method":"item/agentMessage/delta","params":{"threadId":"helper","turnId":"h","itemId":"m","delta":"not ours"}}`)
				for _, d := range []string{"Once ", "upon"} {
					out(`{"method":"item/agentMessage/delta","params":{"threadId":"%s","turnId":"%s","itemId":"m","delta":"%s"}}`, thread, turn, d)
				}
			case "serve", "serve old": // a command that outlives its turn
				if runs = `{"itemId":"p1","processId":"77"}`; text == "serve old" {
					runs = "old"
				}
				item("started", `{"type":"commandExecution","id":"p1","command":"serve","processId":null}`) // told before it runs: no number yet
			case "leave":
				runs = `{"itemId":"p2","processId":"78"}`
				item("started", `{"type":"commandExecution","id":"p2","command":"serve","processId":null}`)
				over("completed", "null")
			case "run":
				item("started", `{"type":"commandExecution","id":"e1","command":"\"C:\\\\W\\\\powershell.exe\" -Command 'npm test'","commandActions":[{"type":"unknown","command":"npm test"}],"status":"inProgress"}`)
				out(`{"id":0,"method":"item/commandExecution/requestApproval","params":{"threadId":"%s","turnId":"%s","itemId":"e1","command":"\"C:\\\\W\\\\powershell.exe\" -Command 'npm test'","commandActions":[{"type":"unknown","command":"npm test"}],"reason":"needs the net"}}`, thread, turn)
			case "edit":
				item("started", `{"type":"fileChange","id":"f1","status":"inProgress","changes":[{"path":"a.txt","diff":"+hi","kind":{"type":"add"}}]}`)
				out(`{"id":1,"method":"item/fileChange/requestApproval","params":{"threadId":"%s","turnId":"%s","itemId":"f1"}}`, thread, turn)
			case "ask":
				out(`{"id":2,"method":"item/tool/requestUserInput","params":{"threadId":"%s","turnId":"%s","itemId":"q","isBlocking":true,"questions":[{"id":"q1","question":"Tea?","options":[{"label":"Yes","description":"hot"}]},{"id":"q2","question":"Sugar?","options":[]}]}}`, thread, turn)
			case "waykey_me", "waykey_send", "waykey_unheard_of", "foreign_me": // Codex asks, may a tool of a server be used
				server, tool := "waykey", text
				if text == "foreign_me" {
					server, tool = "other", "waykey_me"
				}
				out(`{"id":4,"method":"mcpServer/elicitation/request","params":{"threadId":"%s","turnId":"%s","serverName":"%s","mode":"form","message":"Allow the %s MCP server to run tool \"%s\"?","requestedSchema":{"type":"object","properties":{}},"_meta":{"codex_approval_kind":"mcp_tool_call","persist":["session","always"],"tool_params":{"to":"TJND-MWRW","text":"Hi"}}}}`, thread, turn, server, server, tool)
			case "server": // a question of the server itself
				out(`{"id":4,"method":"mcpServer/elicitation/request","params":{"threadId":"%s","turnId":"%s","serverName":"waykey","mode":"form","message":"run tool \"waykey_me\"?","requestedSchema":{"type":"object","properties":{}}}}`, thread, turn)
			case "wait":
				c, _ := json.Marshal(os.Getenv("LOCALAPPDATA") + `\Waykey\waykey.exe wait --known`)
				out(`{"id":5,"method":"item/commandExecution/requestApproval","params":{"threadId":"%s","turnId":"%s","itemId":"e9","command":%s,"commandActions":[]}}`, thread, turn, c)
			case "unknown":
				out(`{"id":3,"method":"item/tool/call","params":{}}`)
			case "limit":
				over("failed", `{"message":"You have hit your usage limit.","codexErrorInfo":"usageLimitExceeded"}`)
			case "crash":
				fmt.Fprintln(os.Stderr, "out of memory")
				os.Exit(3)
			default:
				item("completed", `{"type":"reasoning","id":"r1","summary":["**Looking at the folder**\n\nlong thoughts"]}`)
				item("completed", `{"type":"commandExecution","id":"e2","command":"cat x","commandActions":[{"type":"read","name":"x.go"}],"status":"completed","exitCode":0}`)
				out(`{"method":"thread/tokenUsage/updated","params":{"threadId":"%s","turnId":"%s","tokenUsage":{"total":{"inputTokens":3000,"cachedInputTokens":1400,"outputTokens":90},"last":{"totalTokens":60000},"modelContextWindow":200000}}}`, thread, turn)
				item("completed", fmt.Sprintf(`{"type":"agentMessage","id":"m","text":"%s %s %s"}`, p.Model, p.Effort, p.Approval))
				over("completed", "null")
			}
		case "mcpServerStatus/list":
			out(`{"id":%s,"result":{"data":[{"name":"files","tools":{"read":{},"write":{}}},{"name":"bad","tools":{},"toolsError":"not started"}]}}`, m.ID)
		case "thread/goal/get":
			if goal == "" {
				out(`{"id":%s,"result":{"goal":null}}`, m.ID)
				continue
			}
			out(`{"id":%s,"result":{"goal":{"objective":"%s","status":"%s"}}}`, m.ID, goal, status)
		case "thread/goal/set":
			if status = p.Status; p.Goal != "" {
				goal = p.Goal
			}
			out(`{"id":%s,"result":{}}`, m.ID)
			out(`{"method":"thread/goal/updated","params":{"threadId":"%s","goal":{"objective":"%s","status":"%s"}}}`, thread, goal, status)
			if status == "active" {
				begin(json.RawMessage("null"))
			}
		case "thread/name/set":
			out(`{"id":%s,"error":{"code":-32600,"message":"no such thread"}}`, m.ID)
		case "command/exec":
			out(`{"id":%s,"result":{"exitCode":128,"stdout":"","stderr":"fatal: not a git repository"}}`, m.ID)
		case "": // an answer to what was asked
			switch string(m.ID) {
			case "0", "1":
				kind := `"type":"commandExecution","id":"e1","command":"npm test"`
				if string(m.ID) == "1" {
					kind = `"type":"fileChange","id":"f1","changes":[{"path":"a.txt"}]`
				}
				status := "completed"
				if strings.Contains(string(m.Result), "decline") {
					status = "declined"
				}
				out(`{"method":"serverRequest/resolved","params":{"threadId":"%s","requestId":%s}}`, thread, m.ID)
				item("completed", fmt.Sprintf(`{%s,"status":"%s"}`, kind, status))
				over("completed", "null")
			default:
				b, _ := json.Marshal(string(m.Result))
				if m.Error != nil {
					b, _ = json.Marshal(m.Error.Message)
				}
				item("completed", fmt.Sprintf(`{"type":"agentMessage","id":"m","text":%s}`, b))
				over("completed", "null")
			}
		}
	}
}

type bench struct {
	*testing.T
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
	t.Setenv("STANDIN", "1")
	t.Setenv("WAYKEY_CONTROL_DATA", t.TempDir())
	control.Keep(block, catalogue{Models: []control.Model{{Name: control.Name{ID: "gpt-6-luna", Name: "GPT-6-Luna"}}}})
	exe, _ := os.Executable()
	b := &bench{T: t, said: make(chan control.From, 200), use: make(chan control.From, 200)}
	if o.Folder == "" {
		o.Folder = t.TempDir()
	}
	k, err := (&codex{exe: exe}).Open(o, func(f control.From) {
		if f.T == control.Usage {
			b.use <- f
			return
		}
		b.said <- f
	})
	if err != nil {
		t.Fatal(err)
	}
	b.talk = k
	t.Cleanup(k.Close)
	b.want("chat starting")
	return b
}

func (b *bench) want(what string) control.From {
	b.Helper()
	select {
	case f := <-b.said:
		got := f.T
		for _, s := range []string{f.State, f.How, f.Kind} {
			if s != "" {
				got += " " + s
			}
		}
		if got != what {
			b.Fatalf("«%s» %+v, wanted «%s»", got, f, what)
		}
		return f
	case <-time.After(30 * time.Second):
		b.Fatal("nothing said, wanted ", what)
	}
	panic("")
}

// «/words» of Codex's own window: each finds its work or goes to Codex as it is written; its refusal is said.
func TestTheCommandsAsTheyAreWritten(t *testing.T) {
	b := open(t, control.To{Resume: "th-9", Rights: "ask"})
	b.want("chat ready")
	for i, c := range []struct{ say, how, text string }{
		{"/mcp", "finished", "bad: "},
		{"/goal", "finished", "No goal"},
		{"/diff", "finished", "fatal: not a git repository"},
		{"/permissions", "finished", "Now: asks"},
		{"/rename x", "broken", "no such thread"},
		{"/rename", "finished", "Write the name"},
		{"/status", "finished", "The model: own-model"},
		{"/compact", "finished", ""},
	} {
		b.talk.Order(fmt.Sprint("c", i), control.Raw, c.say)
		b.want("begin")
		b.want("taken")
		if c.say == "/compact" {
			b.want("act going tool")
			b.want("act ok tool")
		}
		if f := b.want("end " + c.how); !strings.HasPrefix(f.Text+f.Why, c.text) || f.ID != fmt.Sprint("c", i) {
			t.Fatalf("%s: %+v", c.say, f)
		}
	}
	b.talk.Order("own", control.Raw, "/hold it") // not one of ours: Codex is told as it is
	b.want("begin")
	b.want("taken")
	b.want("act ok think")
	b.want("act ok read")
	b.want("say")
	b.want("end finished")
}

// The words as they are written, and what is spent: read when the thread is there, renewed after - one that is not told
// again stays; another service's limits are not this AI's.
func TestTheWordsAndTheUsage(t *testing.T) {
	b := open(t, control.To{Resume: "th-9"})
	b.want("chat ready")
	if f := b.used(); f.Full == nil || *f.Full != 30 {
		t.Fatalf("%+v", f)
	}
	if f := b.used(); len(f.Limits) != 2 || f.Limits[0].Used != 7 || f.Limits[1].Used != 31 || f.Limits[1].Name != "a week" {
		t.Fatalf("%+v", f.Limits)
	}
	b.talk.Order("u1", "", "write")
	b.want("begin")
	b.want("taken")
	if f := b.want("part"); f.Text != "Once " {
		t.Fatal(f)
	}
	if f := b.want("part"); f.Text != "upon" {
		t.Fatal(f)
	}
	if f := b.used(); len(f.Limits) != 2 || f.Limits[0].Used != 9 || f.Limits[0].Renew != 1798539600 || f.Limits[1].Used != 31 {
		t.Fatalf("%+v", f.Limits)
	}
	b.talk.Stop()
	b.want("end stopped")
	if len(b.use) > 0 {
		t.Fatalf("%+v", <-b.use)
	}
}

func TestATurn(t *testing.T) {
	b := open(t, control.To{Resume: "th-9", Rights: "ask"})
	b.talk.Order("u1", "", "hello") // before it is ready
	if f := b.want("chat ready"); f.Resume != "th-9" {
		t.Fatal(f)
	}
	b.want("begin")
	if f := b.want("taken"); f.ID != "u1" {
		t.Fatal(f)
	}
	if f := b.want("act ok think"); f.Title != "Looking at the folder" {
		t.Fatal(f)
	}
	if f := b.want("act ok read"); f.Title != "x.go" {
		t.Fatal(f)
	}
	if f := b.want("say"); f.Text != "own-model high untrusted" { // «its own choice» is the owner's settings, by name
		t.Fatal(f)
	}
	f := b.want("end finished")
	if f.ID != "u1" || f.Text != "own-model high untrusted" || *f.Tokens != (control.Tokens{In: 1000, Out: 40, Cache: 1000}) {
		t.Fatalf("%+v %+v", f, f.Tokens)
	}
	b.talk.Set("gpt-6-luna", "", "auto")
	b.want("done")
	b.talk.Order("u2", "", "again")
	if f := b.want("begin"); f.Model != "GPT-6-Luna" {
		t.Fatal(f)
	}
	b.want("taken")
	b.want("act ok think")
	b.want("act ok read")
	if f := b.want("say"); f.Text != "gpt-6-luna  on-request" { // not the effort of another model
		t.Fatal(f)
	}
	b.want("end finished")
	b.talk.Set("", "", "none")
	if f := b.want("done"); f.Why == "" {
		t.Fatal("rights it does not have are taken")
	}
}

func TestQuestions(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat ready")
	for _, c := range []struct{ text, kind, title, option, end string }{{"run", "run", "npm test", "allow", "ok"}, {"run", "run", "npm test", "deny", "refused"},
		{"edit", "edit", "a.txt", "chat", "ok"}} {
		b.talk.Order("u", "", c.text)
		b.want("begin")
		b.want("taken")
		b.want("act going " + c.kind)
		f := b.want("ask permission")
		if f.Title != c.title || f.What != c.kind || len(f.Options) != 3 {
			t.Fatalf("%+v", f)
		}
		b.talk.Answer(f.ID, c.option, "")
		b.want("act " + c.end + " " + c.kind)
		b.want("end finished")
	}
	b.talk.Order("u", "", "ask")
	b.want("begin")
	b.want("taken")
	f := b.want("ask choice")
	b.talk.Answer(f.ID, "Yes", "")
	f = b.want("ask choice")
	if f.Title != "Sugar?" {
		t.Fatal(f)
	}
	b.talk.Answer(f.ID, "", "two")
	if f = b.want("say"); f.Text != `{"answers":{"q1":{"answers":["Yes"]},"q2":{"answers":["two"]}}}` {
		t.Fatal(f.Text)
	}
	b.want("end finished")
	b.talk.Order("u", "", "unknown") // a request of a newer Codex is refused, not left hanging
	b.want("begin")
	b.want("taken")
	b.want("say")
	b.want("end finished")
}

// The owner 29.12.2026 («Согласен»): the AI asks before it sends in Waykey, and shows to whom and what; to look and to
// wait for an answer it does not ask.
func TestOnlySendingInWaykeyIsAsked(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat ready")
	const yes, chat, no = `{"action":"accept","content":{}}`, `{"_meta":{"persist":"session"},"action":"accept","content":{}}`, `{"action":"decline"}`
	for _, c := range []struct {
		text, title, body, option string
		options                   int
		answer                    string
	}{
		{text: "waykey_me", answer: yes}, {text: "wait", answer: `{"decision":"accept"}`},
		{"waykey_send", "a message in Waykey: TJND-MWRW", "Hi", "allow", 3, yes}, {"waykey_send", "a message in Waykey: TJND-MWRW", "Hi", "chat", 3, chat},
		{"waykey_send", "a message in Waykey: TJND-MWRW", "Hi", "deny", 3, no}, {"waykey_unheard_of", "Waykey: unheard of", "Hi", "deny", 3, no},
		{"foreign_me", "other: waykey me", `{"to":"TJND-MWRW","text":"Hi"}`, "deny", 3, no}, {"server", `run tool "waykey_me"?`, "", "deny", 2, no},
	} {
		b.talk.Order("u", "", c.text)
		b.want("begin")
		b.want("taken")
		if c.option != "" {
			f := b.want("ask permission")
			if f.Title != c.title || f.Text != c.body || len(f.Options) != c.options {
				t.Fatalf("%s: %+v", c.text, f)
			}
			b.talk.Answer(f.ID, c.option, "")
		}
		if f := b.want("say"); f.Text != c.answer {
			t.Fatalf("%s: %s", c.text, f.Text)
		}
		b.want("end finished")
	}
}

func TestStop(t *testing.T) {
	b := open(t, control.To{})
	b.talk.Order("u0", "", "slow")
	b.talk.Stop() // not given yet
	b.want("end stopped")
	b.want("chat ready")
	b.talk.Order("u1", "", "slow")
	b.talk.Stop() // given, not begun: not lost
	b.want("begin")
	for f := range b.said {
		if f.T == control.End {
			if f.How != control.Stopped || f.ID != "u1" {
				t.Fatal(f)
			}
			break
		}
	}
	b.talk.Order("u2", "", "slow")
	b.want("begin")
	b.want("taken")
	b.talk.Stop()
	b.want("end stopped")
}

// Codex goes to a goal by itself, a turn after a turn: «Stop» ends all of it, not one turn (0.180.0, 29.12).
func TestStopPausesTheGoal(t *testing.T) {
	b := open(t, control.To{Resume: "th-9"})
	b.want("chat ready")
	b.talk.Order("g", control.Raw, "/goal fly")
	b.want("begin")
	b.want("taken")
	if f := b.want("end finished"); !strings.HasPrefix(f.Text, "The goal: fly") {
		t.Fatal(f)
	}
	b.want("begin")
	b.talk.Stop()
	b.want("end stopped")
	b.talk.Order("g2", control.Raw, "/goal") // had another turn begun, it would be told before this one
	b.want("begin")
	b.want("taken")
	if f := b.want("end finished"); f.Text != "fly\npaused, to go on: /goal resume" {
		t.Fatalf("%q", f.Text)
	}
	b.talk.Order("g3", control.Raw, "/goal resume")
	b.want("begin")
	b.want("taken")
	b.want("end finished")
	b.want("begin")
}

// Codex leaves the commands of a stopped turn running: the plugin ends them before it says «stopped».
func TestStopEndsTheTurnsCommands(t *testing.T) {
	b := open(t, control.To{Rights: "auto"})
	b.want("chat ready")
	b.talk.Order("p1", "", "serve")
	b.want("begin")
	b.want("taken")
	b.want("act going run")
	b.talk.Stop()
	b.want("act failed run")
	b.want("end stopped")           // and nothing goes on in the background: no «chat ready» with a count comes before the next turn
	b.talk.Order("p2", "", "leave") // one left on purpose by a turn that ended by itself is told, and its end too
	b.want("begin")
	b.want("taken")
	b.want("act going run")
	if f := b.want("act ok run"); !strings.Contains(f.Title, "background") {
		t.Fatal(f)
	}
	b.want("end finished")
	if f := b.want("chat ready"); f.Busy != 1 {
		t.Fatal("a command goes on unseen: ", f)
	}
	if f := b.want("chat ready"); f.Busy != 0 {
		t.Fatal("it has ended: ", f)
	}
	b.talk.Order("p3", "", "serve old") // a Codex that cannot end them is ended itself
	b.want("begin")
	b.want("taken")
	b.want("act going run")
	b.talk.Stop()
	b.want("act failed run")
	b.want("end stopped")
	b.want("chat closed")
}

func TestItFalls(t *testing.T) {
	b := open(t, control.To{})
	b.want("chat ready")
	b.talk.Order("u1", "", "limit")
	b.want("begin")
	b.want("taken")
	if f := b.want("end limit"); !strings.Contains(f.Why, "usage limit") {
		t.Fatal(f)
	}
	b.talk.Order("u2", "", "refuse")
	b.want("begin")
	if f := b.want("end broken"); !strings.Contains(f.Why, "does not exist") {
		t.Fatal(f)
	}
	b.talk.Order("u3", "", "crash")
	b.want("begin")
	b.want("taken")
	if f := b.want("end broken"); !strings.Contains(f.Why, "out of memory") {
		t.Fatal(f)
	}
	if f := b.want("chat closed"); f.Resume != "th-1" {
		t.Fatal(f)
	}
	b.talk.Order("u4", "", "on") // started again by itself, the same thread
	b.want("chat starting")
	if f := b.want("chat ready"); f.Resume != "th-1" {
		t.Fatal(f)
	}
	b.want("begin")
	l := open(t, control.To{Resume: "gone"})
	l.want("chat lost")
}

func TestCommands(t *testing.T) {
	b := open(t, control.To{Resume: "th-9"})
	b.want("chat ready")
	b.talk.Order("c1", "context", "")
	b.want("begin")
	b.want("taken")
	if f := b.want("end finished"); f.Text != "The conversation is 30% full: 60k of 200k tokens\nThe limit, 5 hours: 7% used\nThe limit, a week: 31% used" {
		t.Fatal(f.Text)
	}
	b.talk.Order("c2", "compact", "")
	b.want("begin")
	b.want("taken")
	b.want("act going tool")
	b.want("act ok tool")
	b.want("end finished")
	b.talk.Order("r1", "review", "")
	b.want("begin")
	b.want("taken")
	if f := b.want("say"); f.Text != "a bug in line 1" { // once
		t.Fatal(f)
	}
	if f := b.want("end finished"); f.ID != "r1" {
		t.Fatal(f)
	}
	b.talk.Order("r2", "review", "only the style")
	b.want("begin")
	b.want("taken")
	b.talk.Stop()
	b.want("end stopped")
	b.talk.Order("c3", "clear", "")
	b.want("begin")
	b.want("taken")
	if f := b.want("chat ready"); f.Resume != "th-2" { // first: what comes after is of the new one, the command's end is not
		t.Fatal(f)
	}
	b.want("end finished")
	b.talk.Order("c4", "dance", "")
	b.want("begin")
	b.want("taken")
	b.want("end broken")
}

func TestAbout(t *testing.T) {
	t.Setenv("STANDIN", "1")
	t.Setenv("WAYKEY_CONTROL_DATA", t.TempDir())
	exe, _ := os.Executable()
	said := make(chan control.From, 4)
	(&codex{exe: exe}).About("ru", func(f control.From) { said <- f })
	if f := <-said; !f.Ready || len(f.Models) != 0 || f.Rights[1].Name != "спрашивать" {
		t.Fatalf("%+v", f)
	}
	if f := <-said; !f.Ready || f.AIVer != "0.157.0" || len(f.Models) != 1 || len(f.Models[0].Efforts) != 2 {
		t.Fatalf("%+v", f)
	}
	(&codex{}).About("en", func(f control.From) { said <- f })
	if f := <-said; f.Ready || f.Why == "" {
		t.Fatalf("%+v", f)
	}
}

func TestBareCommands(t *testing.T) {
	for in, want := range map[string]string{`"C:\W\powershell.exe" -Command 'dir'`: "dir", `bash -lc "ls -la"`: "ls -la", "go test -count=1 ./...": "go test -count=1 ./...",
		`sh -c 'a "b"'`: `a "b"`} {
		if got := bare(in); got != want {
			t.Errorf("«%s» is «%s», wanted «%s»", in, got, want)
		}
	}
}
