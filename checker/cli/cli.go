// Package cli implements the wf command line interface.
package cli

import (
	"fmt"
	"io"
	"strings"

	kit "workflowkit"
)

// Exit codes: 0 pass, 1 fail, 2 checker error.
const (
	ExitPass  = 0
	ExitFail  = 1
	ExitError = 2
)

type command func(args []string, stdout, stderr io.Writer) int

// commands is the command table; later tasks add check, status, next.
var commands = map[string]command{
	"version": runVersion,
}

// Run executes the wf CLI with args (excluding the program name) and returns the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: wf <command> [args]")
		return ExitError
	}
	cmd, ok := commands[args[0]]
	if !ok {
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		return ExitError
	}
	return cmd(args[1:], stdout, stderr)
}

func runVersion(_ []string, stdout, _ io.Writer) int {
	fmt.Fprintln(stdout, strings.TrimSpace(kit.Version))
	return ExitPass
}
