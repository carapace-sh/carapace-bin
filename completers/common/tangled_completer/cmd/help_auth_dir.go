package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_auth_dirCmd = &cobra.Command{
	Use:   "dir",
	Short: "Print the directory where login details are stored",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_auth_dirCmd).Standalone()

	help_authCmd.AddCommand(help_auth_dirCmd)
}
