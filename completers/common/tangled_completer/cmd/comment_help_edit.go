package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var comment_help_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the body or pin of a comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_help_editCmd).Standalone()

	comment_helpCmd.AddCommand(comment_help_editCmd)
}
