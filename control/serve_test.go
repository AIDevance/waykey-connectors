package control

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

// echo - an AI that answers at once.
type echo struct{ closed chan string }

func (e *echo) About(string) From { return From{Block: "echo", Ready: true} }
func (e *echo) Open(o To, say func(From)) (Talk, error) {
	say(From{T: Chat, State: Ready, Resume: "r-" + o.Chat})
	return &echoTalk{e, o.Chat, say}, nil
}

type echoTalk struct {
	e    *echo
	chat string
	say  func(From)
}

func (t *echoTalk) Order(id, text string)  { t.say(From{T: End, ID: id, How: Finished, Text: text}) }
func (t *echoTalk) Answer(_, _, _ string)  {}
func (t *echoTalk) Set(model, _, _ string) { t.say(From{T: Done, What: Set, When: Now, Model: model}) }
func (t *echoTalk) Stop()                  {}
func (t *echoTalk) Do(id string)           { t.say(From{T: Done, What: id, When: Now}) }
func (t *echoTalk) Close()                 { t.e.closed <- t.chat }

// talkTo - a block serving e, lines put in and read out (real pipes, no wait of a term here).
func talkTo(t *testing.T, e *echo) (put func(To), get func() From, end func() error) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- Serve(e, inR, outW); outW.Close() }()
	d := json.NewDecoder(outR)
	return func(m To) {
			b, _ := json.Marshal(m)
			if _, err := inW.Write(append(b, '\n')); err != nil {
				t.Fatal(err)
			}
		}, func() From {
			var f From
			if err := d.Decode(&f); err != nil {
				t.Fatal(err)
			}
			return f
		}, func() error { inW.Close(); return <-done }
}

func TestAConversation(t *testing.T) {
	e := &echo{closed: make(chan string, 4)}
	put, get, end := talkTo(t, e)
	put(To{T: Hello, V: 1, Lang: "ru"})
	if f := get(); f.T != About || f.V != Version || f.Block != "echo" {
		t.Fatalf("about: %+v", f)
	}
	put(To{T: "something new", Chat: "a"}) // a newer host's word: passed over
	put(To{T: Open, Chat: "a"})
	if f := get(); f.T != Chat || f.Chat != "a" || f.State != Ready || f.Resume != "r-a" {
		t.Fatalf("open: %+v", f)
	}
	long := strings.Repeat("я", 1<<20) // past the 64 KB of an ordinary line reader
	put(To{T: Order, Chat: "a", ID: "1", Text: long})
	if f := get(); f.T != End || f.ID != "1" || f.Text != long {
		t.Fatalf("a long order came back as %s %s, %d bytes", f.T, f.ID, len(f.Text))
	}
	put(To{T: Order, Chat: "b", ID: "2", Text: "x"})
	if f := get(); f.T != End || f.Chat != "b" || f.How != Broken || f.Why == "" {
		t.Fatalf("an order to a conversation not open: %+v", f)
	}
	put(To{T: Close, Chat: "a"})
	if f := get(); f.T != Chat || f.State != Closed {
		t.Fatalf("close: %+v", f)
	}
	if c := <-e.closed; c != "a" {
		t.Fatal(c)
	}
	put(To{T: Open, Chat: "a"})
	get()
	if err := end(); err != nil { // the host is gone: every conversation closed
		t.Fatal(err)
	}
	select {
	case <-e.closed:
	case <-time.After(5 * time.Second): // never waited out: the channel is full before end returns
		t.Fatal("a conversation left open")
	}
}
