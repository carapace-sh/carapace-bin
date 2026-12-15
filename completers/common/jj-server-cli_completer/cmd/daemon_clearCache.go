package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemon_clearCacheCmd = &cobra.Command{
	Use:   "clear-cache",
	Short: "Purge cached objects in the local L2 disk CAS directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemon_clearCacheCmd).Standalone()

	daemon_clearCacheCmd.Flags().BoolP("help", "h", false, "Print help")
	daemonCmd.AddCommand(daemon_clearCacheCmd)
}
