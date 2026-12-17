package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var auth_switchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Choose the current account from the list of logged in accounts",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_switchCmd).Standalone()

	auth_switchCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	auth_switchCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(auth_switchCmd).PositionalCompletion(
		tangled.ActionAccounts(),
	)

	authCmd.AddCommand(auth_switchCmd)
}
