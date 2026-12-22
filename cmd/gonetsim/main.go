package main

import (
	"fmt"
	"os"

	"github.com/lachlanharrisdev/gonetsim/cmd"
)

func main() {
	_, _ = fmt.Fprintln(os.Stdout, "Copyright (c) 2026 Lachlan Harris. GoNetSim", cmd.Version)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "gonetsim:", err)
		fmt.Fprintln(os.Stderr, "run 'gonetsim --help' for usage")
		os.Exit(1)
	}
}
