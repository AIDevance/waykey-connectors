package control

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"sync"
)

// AI - what a block written in Go gives Serve: its AI.
type AI interface {
	// About - who the block is and what its AI can do, said at once with what is known; said again when more is known.
	// The texts for people are in lang.
	About(lang string, say func(From))
	// Open - a conversation begins (o.Resume - goes on). What happens in it goes to say, from any goroutine; Serve puts
	// the conversation's name in. Open does not wait for the AI to start: say Starting, then Ready.
	Open(o To, say func(From)) (Talk, error)
}

// Talk - one conversation. Its methods return at once; Close returns when the AI's program is gone.
type Talk interface {
	Order(id, action, text string) // action: "" - words, else one of About's Actions
	Answer(id, option, text string)
	Set(model, effort, rights string) // "" - not changed
	Stop()
	Close()
}

// Serve - the block's whole life: lines from in to ai, its words to out, until Bye or the end of in. Every conversation
// is closed before it returns.
func Serve(ai AI, in io.Reader, out io.Writer) error {
	var mu sync.Mutex
	say := func(f From) {
		b, err := json.Marshal(f)
		if err != nil {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		_, _ = out.Write(append(b, '\n')) // the host is gone - the end of in tells it
	}
	talks := map[string]Talk{}
	defer func() {
		var wg sync.WaitGroup
		for _, t := range talks {
			wg.Go(t.Close)
		}
		wg.Wait()
	}()
	err := Lines(in, func(line []byte) error {
		var m To
		if json.Unmarshal(line, &m) != nil {
			return nil // not a line of this language
		}
		t := talks[m.Chat]
		switch m.T {
		case Hello:
			ai.About(m.Lang, func(f From) { f.T, f.V = About, Version; say(f) })
			return nil
		case Bye:
			return io.EOF
		case Open:
			if m.Chat == "" || t != nil {
				return nil
			}
			n, err := ai.Open(m, func(f From) { f.Chat = m.Chat; say(f) })
			if err != nil {
				say(From{T: Chat, Chat: m.Chat, State: Closed, Why: err.Error()})
				return nil
			}
			talks[m.Chat] = n
			return nil
		}
		if t == nil {
			switch m.T { // an answer the host waits for
			case Order:
				say(From{T: End, Chat: m.Chat, ID: m.ID, How: Broken, Why: "the conversation is not open"})
			case Close:
				say(From{T: Chat, Chat: m.Chat, State: Closed})
			}
			return nil
		}
		switch m.T {
		case Order:
			t.Order(m.ID, m.Option, m.Text)
		case Answer:
			t.Answer(m.ID, m.Option, m.Text)
		case Set:
			t.Set(m.Model, m.Effort, m.Rights)
		case Stop:
			t.Stop()
		case Close:
			t.Close()
			delete(talks, m.Chat)
			say(From{T: Chat, Chat: m.Chat, State: Closed})
		}
		return nil
	})
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

// Lines - each line of r to f, however long; f's error ends it.
func Lines(r io.Reader, f func([]byte) error) error {
	br := bufio.NewReaderSize(r, 64<<10)
	for {
		line, err := br.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) > 0 {
			if e := f(line); e != nil {
				return e
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}
