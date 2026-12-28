// Command waykey-control-codex-cli - the control block of the Codex CLI: it runs OpenAI's «codex app-server» for a host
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
	if err := control.Serve(&codex{exe: find()}, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "codex-cli control:", err)
		os.Exit(1)
	}
}
