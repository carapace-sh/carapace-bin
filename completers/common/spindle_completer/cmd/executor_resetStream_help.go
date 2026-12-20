package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var executor_resetStream_helpCmd = &cobra.Command{
	Use:     "help",
	Short:   "Shows a list of commands or help for one command",
	Aliases: []string{"h"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(executor_resetStream_helpCmd).Standalone()

	executor_resetStreamCmd.AddCommand(executor_resetStream_helpCmd)
}
