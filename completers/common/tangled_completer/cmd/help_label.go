package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Work with the labels of a repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_labelCmd).Standalone()

	helpCmd.AddCommand(help_labelCmd)
}
