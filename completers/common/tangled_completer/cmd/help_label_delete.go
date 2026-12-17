package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_label_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a label",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_label_deleteCmd).Standalone()

	help_labelCmd.AddCommand(help_label_deleteCmd)
}
