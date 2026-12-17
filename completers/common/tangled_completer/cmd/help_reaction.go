package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_reactionCmd = &cobra.Command{
	Use:   "reaction",
	Short: "React to issues, pull requests, or comments in a repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_reactionCmd).Standalone()

	helpCmd.AddCommand(help_reactionCmd)
}
