package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_reaction_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a reaction",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_reaction_deleteCmd).Standalone()

	help_reactionCmd.AddCommand(help_reaction_deleteCmd)
}
