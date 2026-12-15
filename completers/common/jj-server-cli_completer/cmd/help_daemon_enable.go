package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_daemon_enableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable `jj-server-daemon` routing for local JJ Server commands",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_daemon_enableCmd).Standalone()

	help_daemonCmd.AddCommand(help_daemon_enableCmd)
}
