package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_label_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a label",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_label_createCmd).Standalone()

	help_labelCmd.AddCommand(help_label_createCmd)
}
