package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a pull request from a commit",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_createCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_createCmd)
}
