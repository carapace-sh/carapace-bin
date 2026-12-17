package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var git_credentialCmd = &cobra.Command{
	Use:   "credential",
	Short: "Act as a git credential helper that answers with a push token",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(git_credentialCmd).Standalone()

	git_credentialCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	git_credentialCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(git_credentialCmd).PositionalCompletion(
		carapace.ActionValues("erase", "get", "store"),
	)

	gitCmd.AddCommand(git_credentialCmd)
}
