package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/lachlanharrisdev/gonetsim/cmd"
	"github.com/lachlanharrisdev/gonetsim/internal/ui"
)

func main() {
	fmt.Println(ui.Intro(cmd.Version))
	fmt.Println()
	if err := cmd.Execute(); err != nil {
		var usage *cmd.UsageError
		var result *cmd.ResultError
		switch {
		case errors.As(err, &usage):
			fmt.Fprint(os.Stderr, ui.RenderError(err))
			fmt.Fprintln(os.Stderr, "run 'gonetsim --help' for usage")
		case errors.As(err, &result):
			// the command already reported its results; the exit code is the message
		default:
			fmt.Fprint(os.Stderr, ui.RenderError(err))
		}
		os.Exit(1)
	}
}
