package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var reaction_help_createCmd = &cobra.Command{
	Use:   "create",
	Short: "React to an issue, pull request or comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reaction_help_createCmd).Standalone()

	reaction_helpCmd.AddCommand(reaction_help_createCmd)
}
