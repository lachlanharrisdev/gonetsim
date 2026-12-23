package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lachlanharrisdev/gonetsim/internal/script"
	"github.com/lachlanharrisdev/gonetsim/internal/ui"
)

var checkCmd = &cobra.Command{
	Use:   "check <script.lua>...",
	Short: "Compile and validate Lua handler scripts",
	RunE:  runCheck,
}

func runCheck(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return usageErrorf("no script path provided")
	}
	out := cmd.OutOrStdout()
	failed := 0
	for _, path := range args {
		entrypoints, err := script.CheckFile(path)
		if err != nil {
			failed++
			detail := strings.TrimRight(err.Error(), "\n")
			_, _ = fmt.Fprintln(out, ui.FailLine(detail))
			continue
		}
		_, _ = fmt.Fprintln(out, ui.OKLine(path+" ("+strings.Join(entrypoints, ", ")+")"))
	}
	if failed > 0 {
		summary := fmt.Sprintf("%d of %d scripts failed", failed, len(args))
		_, _ = fmt.Fprintln(out, "\n"+summary)
		return resultErrorf("%s", summary)
	}
	return nil
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
