package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_comment_replyCmd = &cobra.Command{
	Use:   "reply",
	Short: "Reply to a comment on an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_comment_replyCmd).Standalone()

	help_commentCmd.AddCommand(help_comment_replyCmd)
}
