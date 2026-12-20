package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var admin_member_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add an account as a member",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_member_addCmd).Standalone()

	admin_member_addCmd.Flags().BoolP("help", "h", false, "Print help")
	admin_memberCmd.AddCommand(admin_member_addCmd)

	carapace.Gen(admin_member_addCmd).PositionalCompletion(
		tangled.ActionAccountDids(),
	)
}
