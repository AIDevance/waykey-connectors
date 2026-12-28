// Command waykey-control-claude-code - the control block of Claude Code: it runs Anthropic's «claude» program for a host
// (Waykey) by the control language of ../../control/PROTOCOL.md.
package main

import (
	"fmt"
	"os"

	"github.com/AIDevance/waykey-connectors/control"
)

var version = "1.0.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	if err := control.Serve(&claude{exe: find()}, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "claude-code control:", err)
		os.Exit(1)
	}
}
