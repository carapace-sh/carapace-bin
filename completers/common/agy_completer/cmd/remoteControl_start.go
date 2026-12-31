package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var remoteControlStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Register and start the remote-control daemon",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(remoteControlStartCmd).Standalone()

	remoteControlStartCmd.Flags().String("name", "", "Set this machine's instance name shown in Remote Control")
	remoteControlStartCmd.Flags().Bool("session", false, "Register the daemon login-scoped (stops at logout) instead of starting at boot")

	remoteControlCmd.AddCommand(remoteControlStartCmd)
}
