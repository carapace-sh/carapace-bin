package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Add or remove the labels of an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_labelCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_labelCmd)
}
