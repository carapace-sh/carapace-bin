package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_help_switchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Choose the account that commands act as by default",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_help_switchCmd).Standalone()

	auth_helpCmd.AddCommand(auth_help_switchCmd)
}
