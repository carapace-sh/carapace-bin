package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_admin_repairHandoverCmd = &cobra.Command{
	Use:   "repair-handover",
	Short: "Convert and drop the seeds a settled handover left behind. Without a repo, every repo is swept in the background and the knot logs each outcome",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_admin_repairHandoverCmd).Standalone()

	help_adminCmd.AddCommand(help_admin_repairHandoverCmd)
}
