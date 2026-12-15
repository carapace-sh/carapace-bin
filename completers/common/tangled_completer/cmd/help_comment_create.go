package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_comment_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Comment on an issue or pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_comment_createCmd).Standalone()

	help_commentCmd.AddCommand(help_comment_createCmd)
}
