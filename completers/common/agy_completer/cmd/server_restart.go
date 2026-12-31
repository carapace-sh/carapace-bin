package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var serverRestartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Safely restart the shared local CLI server",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(serverRestartCmd).Standalone()

	serverRestartCmd.Flags().Bool("force", false, "Restart immediately without prompting even if conversations are active")
	serverRestartCmd.Flags().Bool("wait", false, "Wait until all active conversations finish before restarting (no hard timeout)")

	serverCmd.AddCommand(serverRestartCmd)
}
