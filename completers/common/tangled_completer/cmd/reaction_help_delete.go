package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var reaction_help_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a reaction",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reaction_help_deleteCmd).Standalone()

	reaction_helpCmd.AddCommand(reaction_help_deleteCmd)
}
