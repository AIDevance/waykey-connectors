//go:build windows

// fake - the test stand-in for waykey.exe, codex.exe, explorer.exe and ChatGPT.exe; what it plays is its own file
// name. It never runs anything and never touches the real Waykey or Codex: it only records its argv into FAKE_DIR.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func cmdline() string {
	p := syscall.GetCommandLine()
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

func record(file string, v any) {
	b, _ := json.Marshal(v)
	f, err := os.OpenFile(filepath.Join(os.Getenv("FAKE_DIR"), file), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		os.Exit(9)
	}
	f.Write(append(b, '\n'))
	f.Close()
}

func main() {
	dir := os.Getenv("FAKE_DIR")
	name := strings.ToLower(filepath.Base(os.Args[0]))
	args := os.Args[1:]
	switch {
	case strings.HasPrefix(name, "chatgpt"):
		time.Sleep(time.Hour)
	case strings.HasPrefix(name, "fakewaykey"):
		record("waykey-calls.log", args)
		if len(args) > 0 && args[0] == "status" {
			fmt.Println(`{"Card":"Codex · app · TAGX1","AI":"listening","WaitsKnown":1,"WaitsOpen":0,"Version":"0.6.1-fake"}`)
			return
		}
		if len(args) > 0 && args[0] == "wait" {
			ms, _ := filepath.Glob(filepath.Join(dir, "wait-*.jsonl"))
			sort.Strings(ms)
			for _, m := range ms {
				used := m + ".used"
				if os.Rename(m, used) == nil {
					b, _ := os.ReadFile(used)
					os.Stdout.Write(b)
					return
				}
			}
			time.Sleep(10 * time.Minute) // nothing: a wait holds (ended by its timeout or a kill)
			return
		}
		os.Exit(2)
	case strings.HasPrefix(name, "codex"):
		var done []string
		if d := os.Getenv("FAKE_DONE_DIR"); d != "" {
			es, _ := os.ReadDir(d)
			for _, e := range es {
				done = append(done, e.Name())
			}
		}
		record("codex-calls.log", map[string]any{"args": args, "cmdline": cmdline(), "done": done})
		if _, err := os.Stat(filepath.Join(dir, "codex-fail")); err == nil {
			fmt.Println("fake failure")
			os.Exit(3)
		}
		fmt.Println("queued")
	case strings.HasPrefix(name, "fakeexplorer"):
		record("explorer-calls.log", args)
		os.Exit(1) // the real explorer.exe returns 1 after opening a link
	default:
		os.Exit(7)
	}
}
