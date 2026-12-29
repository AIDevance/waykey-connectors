package control

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// What every block written in Go needs beside the language itself.

// NewID - a UUID (version 4).
func NewID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Cut - s of n signs at most.
func Cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// Short - a path within folder without the folder.
func Short(folder, p string) string {
	if r, err := filepath.Rel(folder, p); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	if home, err := os.UserHomeDir(); err == nil { // not the whole way to it, nor the person's name
		if r, err := filepath.Rel(home, p); err == nil && !strings.HasPrefix(r, "..") {
			return "~" + string(filepath.Separator) + r
		}
	}
	return p
}

// Stamp - this very program: another size, date or version of the block gives another one. "" - it is not there.
func Stamp(version, exe string) string {
	fi, err := os.Stat(exe)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s %d %d", version, fi.Size(), fi.ModTime().Unix())
}

func at(block string) string {
	d, err := os.UserCacheDir()
	if v := os.Getenv("WAYKEY_CONTROL_DATA"); v != "" {
		d, err = v, nil
	}
	if err != nil {
		return ""
	}
	return filepath.Join(d, "AIDevance", "agent-control", block+".json")
}

// Kept - what the block kept between its starts (Keep) into v; false - nothing.
func Kept(block string, v any) bool {
	b, err := os.ReadFile(at(block))
	return err == nil && json.Unmarshal(b, v) == nil
}

// Keep - v for the next start: a list read from the AI's program, never anything of its account.
func Keep(block string, v any) {
	p := at(block)
	b, err := json.Marshal(v)
	if p == "" || err != nil || os.MkdirAll(filepath.Dir(p), 0o700) != nil {
		return
	}
	if os.WriteFile(p+".new", b, 0o600) == nil {
		_ = os.Rename(p+".new", p)
	}
}
