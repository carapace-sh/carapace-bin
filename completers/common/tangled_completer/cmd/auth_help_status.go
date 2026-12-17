package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_help_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check the authentication status of all logged in accounts",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_help_statusCmd).Standalone()

	auth_helpCmd.AddCommand(auth_help_statusCmd)
}
