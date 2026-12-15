package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_resubmitCmd = &cobra.Command{
	Use:   "resubmit",
	Short: "Submit a new version of a pull request's commits",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_resubmitCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_resubmitCmd)
}
