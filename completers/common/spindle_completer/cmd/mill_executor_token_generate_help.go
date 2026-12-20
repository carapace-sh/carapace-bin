package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var mill_executor_token_generate_helpCmd = &cobra.Command{
	Use:     "help",
	Short:   "Shows a list of commands or help for one command",
	Aliases: []string{"h"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executor_token_generate_helpCmd).Standalone()

	mill_executor_token_generateCmd.AddCommand(mill_executor_token_generate_helpCmd)
}
