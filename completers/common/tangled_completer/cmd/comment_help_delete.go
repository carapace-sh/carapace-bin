package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var comment_help_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_help_deleteCmd).Standalone()

	comment_helpCmd.AddCommand(comment_help_deleteCmd)
}
