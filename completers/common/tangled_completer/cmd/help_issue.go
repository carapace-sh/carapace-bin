package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issueCmd = &cobra.Command{
	Use:   "issue",
	Short: "Operate on issues in a repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issueCmd).Standalone()

	helpCmd.AddCommand(help_issueCmd)
}
