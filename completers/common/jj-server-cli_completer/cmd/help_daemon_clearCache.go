package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_daemon_clearCacheCmd = &cobra.Command{
	Use:   "clear-cache",
	Short: "Purge cached objects in the local L2 disk CAS directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_daemon_clearCacheCmd).Standalone()

	help_daemonCmd.AddCommand(help_daemon_clearCacheCmd)
}
