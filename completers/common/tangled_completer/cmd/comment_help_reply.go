package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var comment_help_replyCmd = &cobra.Command{
	Use:   "reply",
	Short: "Reply to a comment on an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_help_replyCmd).Standalone()

	comment_helpCmd.AddCommand(comment_help_replyCmd)
}
