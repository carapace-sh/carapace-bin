package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_reaction_createCmd = &cobra.Command{
	Use:   "create",
	Short: "React to an issue, pull request or comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_reaction_createCmd).Standalone()

	help_reactionCmd.AddCommand(help_reaction_createCmd)
}
