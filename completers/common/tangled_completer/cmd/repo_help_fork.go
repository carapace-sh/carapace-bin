package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_forkCmd = &cobra.Command{
	Use:   "fork",
	Short: "Fork the repository to your account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_forkCmd).Standalone()

	repo_helpCmd.AddCommand(repo_help_forkCmd)
}
