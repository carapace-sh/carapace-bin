package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_commentCmd = &cobra.Command{
	Use:   "comment",
	Short: "Comment on issues or pull requests in a repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_commentCmd).Standalone()

	helpCmd.AddCommand(help_commentCmd)
}
