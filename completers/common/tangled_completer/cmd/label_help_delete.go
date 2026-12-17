package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var label_help_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a label",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(label_help_deleteCmd).Standalone()

	label_helpCmd.AddCommand(label_help_deleteCmd)
}
