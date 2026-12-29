package proc

import "testing"

// The reason is what a person sees in one line: not the warning before it, not the trace after it.
func TestWhy(t *testing.T) {
	for said, want := range map[string]string{
		"":                "",
		"out of memory\n": "out of memory",
		"WARNING: proceeding, even though no aliases\nError: CODEX_HOME points to nowhere\n": "Error: CODEX_HOME points to nowhere",
		"TypeError: x is not a function\n    at run (cli.js:1:2)\n\nNode.js v22.1.0\n":       "TypeError: x is not a function",
	} {
		if got := why(said); got != want {
			t.Errorf("%q: %q, wanted %q", said, got, want)
		}
	}
}
