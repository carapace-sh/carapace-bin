package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var remoteControlCmd = &cobra.Command{
	Use:     "remote-control",
	GroupID: "integration",
	Short:   "Connect this machine to web/mobile Remote Control (start, status, stop)",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(remoteControlCmd).Standalone()
	rootCmd.AddCommand(remoteControlCmd)
}
