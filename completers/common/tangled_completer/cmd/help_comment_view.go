package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_comment_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show a comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_comment_viewCmd).Standalone()

	help_commentCmd.AddCommand(help_comment_viewCmd)
}
