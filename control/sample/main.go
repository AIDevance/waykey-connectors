// Command sample - a control block without an AI: the smallest whole block, for those who write their own, and the
// stand-in of the hosts' tests. It does what the order's first word says:
//
//	ask WHAT    asks for a permission, then goes on or not
//	slow        works until it is stopped
//	write N     writes N words, one after another
//	fill N      the conversation is N percent full from now on
//	fail        ends with the provider's limit
//	crash       the block itself falls
//	else        three steps, then the same words back
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
)

var version = "1.1.0"

type sample struct{ ru bool }

func (s *sample) About(lang string, say func(control.From)) {
	s.ru = lang == "ru"
	n := func(id, ru, en string) control.Name {
		if s.ru {
			return control.Name{ID: id, Name: ru}
		}
		return control.Name{ID: id, Name: en}
	}
	say(control.From{Block: "sample", Version: version, AI: "Sample", AIVer: "1", Ready: true,
		Models: []control.Model{{Name: control.Name{ID: "big", Name: "Big"}, Efforts: []string{"low", "high"}},
			{Name: control.Name{ID: "small", Name: "Small"}}},
		Rights: []control.Name{n("all", "сам решает", "decides itself"), n("ask", "спрашивать", "asks")},
		Actions: []control.Name{n(control.Compact, "Сжать беседу", "Compact"), n("clear", "Новая беседа", "New conversation"),
			n(control.Raw, "Своя команда", "Your own command")},
		Commands: []control.Command{{ID: "echo", Hint: "[words]", Note: n("", "повторить слова", "says the words again").Name}},
		Tells:    []string{control.TellsFull, control.TellsLimits}})
}

func (s *sample) Open(o control.To, say func(control.From)) (control.Talk, error) {
	if o.Folder != "" {
		if _, err := os.Stat(o.Folder); err != nil {
			return nil, err
		}
	}
	t := &talk{say: say, model: o.Model, resume: o.Resume, asks: map[string]chan string{}}
	if t.model == "" {
		t.model = "big"
	}
	if t.resume == "" {
		t.resume = fmt.Sprintf("sample-%d", time.Now().UnixNano())
	}
	say(control.From{T: control.Chat, State: control.Starting})
	say(control.From{T: control.Chat, State: control.Ready, Resume: t.resume})
	return t, nil
}

type talk struct {
	say    func(control.From)
	wg     sync.WaitGroup
	mu     sync.Mutex
	model  string
	resume string
	stop   chan struct{} // of the turn that goes on
	asks   map[string]chan string
	seen   map[string]bool
}

func (t *talk) Order(id, action, text string) {
	switch action {
	case "":
	case control.Raw: // «/echo x»: any word the owner writes, as it is
		text = "command " + strings.TrimPrefix(text, "/")
	default:
		text = "command " + action + " " + text
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.seen[id] {
		t.say(control.From{T: control.Known, ID: id})
		return
	}
	if t.seen == nil {
		t.seen = map[string]bool{}
	}
	t.seen[id] = true
	stop, model := make(chan struct{}), t.model
	t.stop = stop
	t.wg.Go(func() { t.turn(id, text, model, stop) })
}

func (t *talk) turn(id, text, model string, stop chan struct{}) {
	start := time.Now()
	t.say(control.From{T: control.Taken, ID: id})
	t.say(control.From{T: control.Begin, ID: id, Model: model})
	end := func(how, why, answer string) {
		t.say(control.From{T: control.End, ID: id, How: how, Why: why, Text: answer, Model: model,
			Tokens: &control.Tokens{In: int64(len(text)), Out: int64(len(answer))}, Ms: time.Since(start).Milliseconds()})
	}
	fill := func(n int) {
		t.say(control.From{T: control.Usage, Full: &n, Limits: []control.Quota{{ID: "hours", Name: "5 h", Used: 3, Renew: start.Add(5 * time.Hour).Unix()}}})
	}
	word, rest, _ := strings.Cut(text, " ")
	switch word {
	case "write":
		n, _ := strconv.Atoi(rest)
		var all strings.Builder
		for i := range n {
			w := fmt.Sprintf("word %d ", i+1)
			all.WriteString(w)
			t.say(control.From{T: control.Part, Text: w})
			select {
			case <-stop:
				end(control.Stopped, "", "")
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
		t.say(control.From{T: control.Say, Text: all.String()})
		end(control.Finished, "", all.String())
	case "fill":
		n, _ := strconv.Atoi(rest)
		fill(n)
		end(control.Finished, "", "")
	case "command":
		if strings.HasPrefix(rest, "clear") {
			t.mu.Lock()
			t.resume = fmt.Sprintf("sample-%d", time.Now().UnixNano())
			t.say(control.From{T: control.Chat, State: control.Ready, Resume: t.resume})
			t.mu.Unlock()
		}
		fill(1)
		end(control.Finished, "", "")
	case "ask":
		ch := make(chan string, 1)
		t.mu.Lock()
		t.asks["q"+id] = ch
		t.mu.Unlock()
		t.say(control.From{T: control.Ask, ID: "q" + id, Kind: control.Permission, Title: rest,
			Options: []control.Name{{ID: "allow", Name: "Allow"}, {ID: "chat", Name: "Allow in this chat"}, {ID: "deny", Name: "Deny"}}})
		select {
		case o := <-ch:
			state := control.OK
			if o == "deny" {
				state = control.Refused
			}
			t.say(control.From{T: control.Act, ID: "a" + id, Kind: control.Run, Title: rest, State: state})
			end(control.Finished, "", o)
		case <-stop:
			t.say(control.From{T: control.AskGone, ID: "q" + id})
			end(control.Stopped, "", "")
		}
	case "slow":
		t.say(control.From{T: control.Act, ID: "a" + id, Kind: control.Run, Title: "sleep", State: control.Going})
		<-stop
		t.say(control.From{T: control.Act, ID: "a" + id, Kind: control.Run, Title: "sleep", State: control.Failed})
		end(control.Stopped, "", "")
	case "fail":
		end(control.Limit, "the limit is used up", "")
	case "crash":
		os.Exit(3)
	default:
		for i, k := range []string{control.Read, control.Edit, control.Run} {
			a := control.From{T: control.Act, ID: fmt.Sprintf("a%s-%d", id, i), Kind: k, Title: "step.txt", State: control.Going}
			t.say(a)
			a.State = control.OK
			t.say(a)
		}
		end(control.Finished, "", text)
	}
}

func (t *talk) Answer(id, option, _ string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if ch := t.asks[id]; ch != nil {
		delete(t.asks, id)
		ch <- option
	}
}

func (t *talk) Set(model, effort, rights string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if model != "" && model != "big" && model != "small" {
		t.say(control.From{T: control.Done, What: control.Set, Why: "no such model: " + model})
		return
	}
	if model != "" {
		t.model = model
	}
	t.say(control.From{T: control.Done, What: control.Set, When: control.Next})
}

func (t *talk) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stop != nil {
		close(t.stop)
		t.stop = nil
	}
}

func (t *talk) Close() {
	t.Stop()
	t.wg.Wait()
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	if err := control.Serve(&sample{}, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sample:", err)
		os.Exit(1)
	}
}
