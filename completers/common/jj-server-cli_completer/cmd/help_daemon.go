package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Manage the local two-tier caching `jj-server-daemon` gRPC proxy",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_daemonCmd).Standalone()

	helpCmd.AddCommand(help_daemonCmd)
}
