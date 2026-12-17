package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Add or remove the labels of a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_labelCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_labelCmd)
}
