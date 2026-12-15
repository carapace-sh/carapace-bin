package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_forkCmd = &cobra.Command{
	Use:   "fork",
	Short: "Fork the repository to your account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_forkCmd).Standalone()

	help_repoCmd.AddCommand(help_repo_forkCmd)
}
