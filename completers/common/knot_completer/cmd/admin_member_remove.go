package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var admin_member_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a member",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_member_removeCmd).Standalone()

	admin_member_removeCmd.Flags().BoolP("help", "h", false, "Print help")
	admin_memberCmd.AddCommand(admin_member_removeCmd)

	carapace.Gen(admin_member_removeCmd).PositionalCompletion(
		tangled.ActionAccountDids(),
	)
}
