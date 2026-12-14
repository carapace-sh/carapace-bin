package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_daemon_disableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable `jj-server-daemon` routing and connect directly to `jj-server`",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_daemon_disableCmd).Standalone()

	help_daemonCmd.AddCommand(help_daemon_disableCmd)
}
