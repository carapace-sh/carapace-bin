package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var admin_user_banCmd = &cobra.Command{
	Use:   "ban",
	Short: "Ban an account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_user_banCmd).Standalone()

	admin_user_banCmd.Flags().BoolP("help", "h", false, "Print help")
	admin_userCmd.AddCommand(admin_user_banCmd)

	carapace.Gen(admin_user_banCmd).PositionalCompletion(
		tangled.ActionAccountDids(),
	)
}
