package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AIDevance/waykey-connectors/control"
)

// TestLive - the real program, signed in, with the person's own settings: a few cents of the cheapest model, about two
// minutes of real time (a network and a model answer when they answer). WAYKEY_CODEX_LIVE=1 go test -v -run Live
func TestLive(t *testing.T) {
	if os.Getenv("WAYKEY_CODEX_LIVE") == "" {
		t.Skip("only when asked: it spends tokens")
	}
	c, dir, start := &codex{exe: find(), lang: "ru"}, os.Getenv("WAYKEY_CODEX_LIVE_DIR"), time.Now()
	if dir == "" {
		dir = t.TempDir()
	}
	said := make(chan control.From, 500)
	say := func(f control.From) {
		if len(f.Text) > 160 {
			f.Text = f.Text[:160]
		}
		t.Logf("%5.1fs %s %s %s %s id=%.8s title=%q text=%q why=%q model=%s when=%s busy=%d ms=%d tokens=%v", time.Since(start).Seconds(), f.T, f.State,
			f.How, f.Kind, f.ID, f.Title, f.Text, f.Why, f.Model, f.When, f.Busy, f.Ms, f.Tokens)
		said <- f
	}
	until := func(what string, ok func(control.From) bool) control.From {
		t.Helper()
		for end := time.After(150 * time.Second); ; {
			select {
			case f := <-said:
				if ok(f) {
					return f
				}
				if f.T == control.End || f.State == control.Closed {
					t.Fatalf("%s: over before it", what)
				}
			case <-end:
				t.Fatalf("%s: not in time", what)
			}
		}
	}
	is := func(kind string) func(control.From) bool { return func(f control.From) bool { return f.T == kind } }
	talk, err := c.Open(control.To{Folder: dir, Model: "gpt-6-luna", Effort: "low", Rights: "ask"}, say)
	if err != nil {
		t.Fatal(err)
	}
	talk.Order(control.NewID(), "", "Remember the word kingfisher. Write the word hi into a.txt. Then answer with one word: done")
	for f := (control.From{}); f.T != control.End; {
		f = until("a permission or the end", func(f control.From) bool { return f.T == control.Ask || f.T == control.End })
		if f.T == control.Ask {
			talk.Answer(f.ID, "allow", "")
		} else if f.How != control.Finished {
			t.Fatal(f)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); strings.TrimSpace(string(b)) != "hi" {
		t.Fatalf("a.txt: %q", b)
	}
	for _, rights := range []string{"ask", "auto"} { // a command that waited for its permission is told otherwise by Codex
		talk.Set("", "", rights)
		if f := until("the change", is(control.Done)); f.Why != "" {
			t.Error("rights: ", f.Why)
		}
		talk.Order(control.NewID(), "", "Run this command and wait for it: ping -n 40 127.0.0.1")
		if rights == "ask" {
			talk.Answer(until("the permission", is(control.Ask)).ID, "allow", "")
		} else {
			until("the command", func(f control.From) bool {
				return f.T == control.Act && f.State == control.Going && f.Kind == control.Run
			})
		}
		pings := func() int {
			out, _ := exec.Command("tasklist", "/FI", "IMAGENAME eq ping.exe", "/NH").CombinedOutput()
			return strings.Count(strings.ToLower(string(out)), "ping.exe")
		}
		for n := 0; n < 20 && pings() == 0; n++ {
			time.Sleep(500 * time.Millisecond)
		}
		if pings() == 0 {
			t.Error(rights, ": the command does not run")
		}
		talk.Stop()
		if f := until("the stop", is(control.End)); f.How != control.Stopped {
			t.Error("stopped: ", f)
		}
		time.Sleep(time.Second)
		if n := pings(); n != 0 {
			t.Error(rights, ": stopped, but its command runs on")
		}
	}
	at := time.Now()
	talk.Close()
	t.Logf("closed in %.1fs", time.Since(at).Seconds())
	var resume string
	talk, err = c.Open(control.To{Folder: dir, Model: "gpt-6-luna", Resume: talkSession(talk)}, say)
	if err != nil {
		t.Fatal(err)
	}
	defer talk.Close()
	talk.Order(control.NewID(), "", "Which word did I ask you to remember? Answer with that word only.")
	if f := until("the word", is(control.End)); !strings.Contains(strings.ToLower(f.Text), "kingfisher") {
		t.Fatal("the conversation was forgotten: ", f, resume)
	}
}

func talkSession(t control.Talk) string { return t.(*talk).thread }
