package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_comment_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the body or pin of a comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_comment_editCmd).Standalone()

	help_commentCmd.AddCommand(help_comment_editCmd)
}
