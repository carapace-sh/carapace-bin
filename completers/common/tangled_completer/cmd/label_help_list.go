package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var label_help_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List the labels of the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(label_help_listCmd).Standalone()

	label_helpCmd.AddCommand(label_help_listCmd)
}
