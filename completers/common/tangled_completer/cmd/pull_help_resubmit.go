package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_resubmitCmd = &cobra.Command{
	Use:   "resubmit",
	Short: "Submit a new version of a pull request's commits",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_resubmitCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_resubmitCmd)
}
