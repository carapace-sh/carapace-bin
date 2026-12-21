package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var remoteControlStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the daemon and unregister it",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(remoteControlStopCmd).Standalone()
	remoteControlCmd.AddCommand(remoteControlStopCmd)
}
