package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemon_help_disableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable `jj-server-daemon` routing and connect directly to `jj-server`",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemon_help_disableCmd).Standalone()

	daemon_helpCmd.AddCommand(daemon_help_disableCmd)
}
