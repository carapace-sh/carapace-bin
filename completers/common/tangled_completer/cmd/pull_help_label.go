package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Add or remove the labels of a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_labelCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_labelCmd)
}
