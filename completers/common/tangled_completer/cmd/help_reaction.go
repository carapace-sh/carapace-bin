package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_reactionCmd = &cobra.Command{
	Use:   "reaction",
	Short: "Work with reactions",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_reactionCmd).Standalone()

	helpCmd.AddCommand(help_reactionCmd)
}
