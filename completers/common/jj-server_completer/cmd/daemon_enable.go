package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemon_enableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable `jj-server-daemon` routing for local JJ Server commands",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemon_enableCmd).Standalone()

	daemon_enableCmd.Flags().BoolP("help", "h", false, "Print help")
	daemonCmd.AddCommand(daemon_enableCmd)
}
