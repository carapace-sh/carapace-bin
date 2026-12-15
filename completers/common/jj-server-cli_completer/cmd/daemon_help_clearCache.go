package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemon_help_clearCacheCmd = &cobra.Command{
	Use:   "clear-cache",
	Short: "Purge cached objects in the local L2 disk CAS directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemon_help_clearCacheCmd).Standalone()

	daemon_helpCmd.AddCommand(daemon_help_clearCacheCmd)
}
