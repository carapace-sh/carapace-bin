package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var admin_user_unbanCmd = &cobra.Command{
	Use:   "unban",
	Short: "Unban an account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_user_unbanCmd).Standalone()

	admin_user_unbanCmd.Flags().BoolP("help", "h", false, "Print help")
	admin_userCmd.AddCommand(admin_user_unbanCmd)

	carapace.Gen(admin_user_unbanCmd).PositionalCompletion(
		tangled.ActionAccountDids(),
	)
}
