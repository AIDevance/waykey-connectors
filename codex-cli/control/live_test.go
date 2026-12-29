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

// Every word of the list, as the owner types it, to the real Codex: each ends, with something said.
func TestLiveCommands(t *testing.T) {
	if os.Getenv("WAYKEY_CODEX_LIVE") == "" {
		t.Skip("only when asked: it spends tokens")
	}
	c, dir := &codex{exe: find(), lang: "ru"}, t.TempDir()
	for _, a := range [][]string{{"init", "-q"}, {"-c", "user.name=x", "-c", "user.email=x@x", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, a...)...).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = exec.Command("git", "-C", dir, "add", ".").Run()
	said := make(chan control.From, 900)
	talk, err := c.Open(control.To{Folder: dir, Model: "gpt-6-luna", Effort: "low", Rights: "auto"}, func(f control.From) { said <- f })
	if err != nil {
		t.Fatal(err)
	}
	defer talk.Close()
	words := []string{"goal", "diff", "status", "rename Проверка", "mcp", "skills", "plugins", "apps", "hooks", "ps", "stop", "model", "permissions", "rename",
		"goal Create the file b.txt with the word hi, then you are done", "goal", "goal clear", "goal"} // seen by hand 29.12: an unknown word, /init
	for _, w := range words {
		id, at := control.NewID(), time.Now()
		talk.Order(id, control.Raw, "/"+w)
		for over, end := false, time.After(100*time.Second); !over; {
			select {
			case f := <-said:
				if f.T == control.End && f.ID != id {
					t.Logf("     another turn ended: %s %q %s", f.How, cut(f.Text, 200), f.Why)
				}
				if f.T == control.End && f.ID == id {
					t.Logf("%4.1fs /%s: %s %q %s", time.Since(at).Seconds(), w, f.How, cut(f.Text, 420), f.Why)
					if over = true; f.How != control.Finished || strings.TrimSpace(f.Text) == "" {
						t.Errorf("/%s: %+v", w, f)
					}
				}
			case <-end:
				t.Fatalf("/%s: no end", w)
			}
		}
		if strings.HasPrefix(w, "goal Create") { // Codex goes on by itself till it is stopped, and then rests
			for done, end := false, time.After(60*time.Second); !done; {
				select {
				case f := <-said:
					if f.T == control.Act {
						done = true
						talk.Stop()
					}
				case <-end:
					t.Fatal("it does not go to its goal")
				}
			}
			for quiet, stopped := false, false; !quiet; {
				select {
				case f := <-said:
					if stopped = stopped || f.T == control.End && f.How == control.Stopped; stopped && f.T == control.Begin {
						t.Error("stopped, and it went on")
					}
				case <-time.After(12 * time.Second):
					if quiet = true; !stopped {
						t.Error("not told that it stopped")
					}
				}
			}
		}
	}
}
