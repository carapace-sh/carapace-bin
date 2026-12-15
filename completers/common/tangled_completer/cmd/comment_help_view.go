package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var comment_help_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show a comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_help_viewCmd).Standalone()

	comment_helpCmd.AddCommand(comment_help_viewCmd)
}
