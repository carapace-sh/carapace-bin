package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	"github.com/spf13/cobra"
)

var repo_setDefaultCmd = &cobra.Command{
	Use:   "set-default",
	Short: "Choose which remote to use in this checkout",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_setDefaultCmd).Standalone()

	repo_setDefaultCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_setDefaultCmd.Flags().Bool("unset", false, "Forget the stored choice")
	repo_setDefaultCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(repo_setDefaultCmd).PositionalCompletion(
		git.ActionRemotes(),
	)

	repoCmd.AddCommand(repo_setDefaultCmd)
}
