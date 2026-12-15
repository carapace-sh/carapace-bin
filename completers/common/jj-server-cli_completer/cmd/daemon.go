package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Manage the local two-tier caching `jj-server-daemon` gRPC proxy",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemonCmd).Standalone()

	daemonCmd.Flags().Bool("disable", false, "Disable automatic daemon routing in user configuration")
	daemonCmd.Flags().Bool("enable", false, "Enable automatic daemon routing in user configuration")
	daemonCmd.Flags().BoolP("help", "h", false, "Print help")
	daemonCmd.Flags().Bool("status", false, "Print live daemon status and L1/L2 cache hit metrics")
	rootCmd.AddCommand(daemonCmd)
}
