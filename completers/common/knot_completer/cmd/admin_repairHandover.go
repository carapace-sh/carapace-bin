package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var admin_repairHandoverCmd = &cobra.Command{
	Use:   "repair-handover",
	Short: "Convert and drop the seeds a settled handover left behind. Without a repo, every repo is swept in the background and the knot logs each outcome",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_repairHandoverCmd).Standalone()

	admin_repairHandoverCmd.Flags().BoolP("help", "h", false, "Print help")
	adminCmd.AddCommand(admin_repairHandoverCmd)

	carapace.Gen(admin_repairHandoverCmd).PositionalCompletion(
		tangled.ActionAccountDids(),
	)
}
