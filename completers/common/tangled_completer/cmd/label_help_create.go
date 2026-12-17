package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var label_help_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a label",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(label_help_createCmd).Standalone()

	label_helpCmd.AddCommand(label_help_createCmd)
}
