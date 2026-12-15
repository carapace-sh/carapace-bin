package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_commentCmd = &cobra.Command{
	Use:   "comment",
	Short: "Work with comments",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_commentCmd).Standalone()

	helpCmd.AddCommand(help_commentCmd)
}
