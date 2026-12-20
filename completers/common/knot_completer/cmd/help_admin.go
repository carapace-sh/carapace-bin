package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_adminCmd = &cobra.Command{
	Use:   "admin",
	Short: "Administer a running knot",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_adminCmd).Standalone()

	helpCmd.AddCommand(help_adminCmd)
}
