// Command wf is the workflow kit checker.
package main

import (
	"os"

	"workflowkit/checker/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
