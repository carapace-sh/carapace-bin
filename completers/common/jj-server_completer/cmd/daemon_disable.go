package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemon_disableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable `jj-server-daemon` routing and connect directly to `jj-server`",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemon_disableCmd).Standalone()

	daemon_disableCmd.Flags().BoolP("help", "h", false, "Print help")
	daemonCmd.AddCommand(daemon_disableCmd)
}
