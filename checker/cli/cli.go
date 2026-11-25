// Package cli implements the wf command line interface.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	kit "workflowkit"
	"workflowkit/checker/approval"
	"workflowkit/checker/engine"
	"workflowkit/checker/state"
)

// Exit codes: 0 pass, 1 fail, 2 checker error.
const (
	ExitPass  = 0
	ExitFail  = 1
	ExitError = 2
)

type command func(args []string, stdout, stderr io.Writer) int

// commands is the command table.
var commands = map[string]command{
	"version": runVersion,
	"check":   runCheck,
	"status":  runStatus,
	"next":    runNext,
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

// parse parses args with a per-command flag set writing to stderr. Any parse
// error or positional argument is a usage error.
func parse(name, usage string, args []string, stderr io.Writer, define func(*flag.FlagSet)) bool {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	define(fs)
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "usage: %s\n", usage)
		return false
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected argument %q\nusage: %s\n", fs.Arg(0), usage)
		return false
	}
	return true
}

func checkRoot(root string, stderr io.Writer) bool {
	info, err := os.Stat(root)
	if err != nil {
		fmt.Fprintf(stderr, "cannot read root: %v\n", err)
		return false
	}
	if !info.IsDir() {
		fmt.Fprintf(stderr, "root %q is not a directory\n", root)
		return false
	}
	return true
}

// parseNameList parses `git diff -z` output: NUL-separated names, converted to
// slash form. The result is never nil (empty means no changes).
func parseNameList(out string) []string {
	names := []string{}
	for _, n := range strings.Split(out, "\x00") {
		if n == "" {
			continue
		}
		names = append(names, strings.ReplaceAll(n, `\`, "/"))
	}
	return names
}

// requireTopLevel fails unless root is the repository top level. git prints
// repo-root-relative paths, and the protected patterns are relative to the
// project root, so a project in a subdirectory of a repository is not
// supported in Phase 0. Directories are compared with os.SameFile, never as
// strings.
func requireTopLevel(g approval.GitRunner, root string) error {
	out, err := g.Run(root, "rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("git rev-parse --show-toplevel: %w", err)
	}
	const msg = "precommit/ci require --root to be the repository top level"
	top, err := os.Stat(strings.TrimRight(out, "\r\n"))
	if err != nil {
		return fmt.Errorf("%s: %w", msg, err)
	}
	rootInfo, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("%s: %w", msg, err)
	}
	if !os.SameFile(top, rootInfo) {
		return errors.New(msg)
	}
	return nil
}

// changedFiles computes the changed-file list for a mode. Local mode returns
// nil (the protected-paths check does not run there).
func changedFiles(root, mode, base string) ([]string, error) {
	var args []string
	switch mode {
	case "precommit":
		args = []string{"diff", "--cached", "--name-only", "-z", "--no-renames"}
	case "ci":
		if base == "" {
			base = "origin/main"
		}
		if !engine.ValidBase(base) {
			return nil, fmt.Errorf("invalid base revision %q", base)
		}
		args = []string{"diff", "--name-only", "-z", "--no-renames", base + "...HEAD"}
	default:
		return nil, nil
	}
	g := engine.NewGit()
	if err := requireTopLevel(g, root); err != nil {
		return nil, err
	}
	out, err := g.Run(root, args...)
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return parseNameList(out), nil
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	const usage = "wf check [--root DIR] [--mode local|precommit|ci] [--base REF] [--json]"
	var root, mode, base string
	var asJSON bool
	if !parse("check", usage, args, stderr, func(fs *flag.FlagSet) {
		fs.StringVar(&root, "root", ".", "project root")
		fs.StringVar(&mode, "mode", "local", "local, precommit or ci")
		fs.StringVar(&base, "base", "", "base revision for ci mode (default origin/main)")
		fs.BoolVar(&asJSON, "json", false, "print the JSON report")
	}) {
		return ExitError
	}
	if !checkRoot(root, stderr) {
		return ExitError
	}
	changed, err := changedFiles(root, mode, base)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	rep, err := engine.RunWithOptions(root, mode, changed, engine.Options{Base: base})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	if asJSON {
		data, err := rep.JSON()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return ExitError
		}
		fmt.Fprintln(stdout, strings.TrimRight(string(data), "\n"))
	} else {
		fmt.Fprintln(stdout, strings.TrimRight(rep.Summary(), "\n"))
	}
	return rep.ExitCode()
}

// loadState derives the project state for status and next.
func loadState(name string, args []string, stderr io.Writer) (state.State, bool) {
	var root string
	usage := "wf " + name + " [--root DIR]"
	if !parse(name, usage, args, stderr, func(fs *flag.FlagSet) {
		fs.StringVar(&root, "root", ".", "project root")
	}) || !checkRoot(root, stderr) {
		return state.State{}, false
	}
	g, err := engine.LoadGraph(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return state.State{}, false
	}
	ids, err := engine.ApprovedIDs(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return state.State{}, false
	}
	return state.Derive(g, ids), true
}

func runStatus(args []string, stdout, stderr io.Writer) int {
	s, ok := loadState("status", args, stderr)
	if !ok {
		return ExitError
	}
	fmt.Fprintln(stdout, s.Text())
	return ExitPass
}

func runNext(args []string, stdout, stderr io.Writer) int {
	s, ok := loadState("next", args, stderr)
	if !ok {
		return ExitError
	}
	table, err := state.LoadRolesTable()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	for _, a := range state.NextAll(s, table) {
		fmt.Fprintln(stdout, a.Line())
	}
	return ExitPass
}
