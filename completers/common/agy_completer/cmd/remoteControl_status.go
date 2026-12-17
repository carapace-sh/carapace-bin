package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var remoteControlStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the daemon's status",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(remoteControlStatusCmd).Standalone()
	remoteControlCmd.AddCommand(remoteControlStatusCmd)
}
