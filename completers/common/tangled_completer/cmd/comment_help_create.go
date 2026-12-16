package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var comment_help_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Comment on an issue or pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_help_createCmd).Standalone()

	comment_helpCmd.AddCommand(comment_help_createCmd)
}
