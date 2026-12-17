package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_label_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List the labels of the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_label_listCmd).Standalone()

	help_labelCmd.AddCommand(help_label_listCmd)
}
