package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var run_helpCmd = &cobra.Command{
	Use:     "help",
	Short:   "Shows a list of commands or help for one command",
	Aliases: []string{"h"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(run_helpCmd).Standalone()

	runCmd.AddCommand(run_helpCmd)
}
