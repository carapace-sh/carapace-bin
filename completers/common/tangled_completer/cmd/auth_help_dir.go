package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_help_dirCmd = &cobra.Command{
	Use:   "dir",
	Short: "Print the directory where login details are stored",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_help_dirCmd).Standalone()

	auth_helpCmd.AddCommand(auth_help_dirCmd)
}
