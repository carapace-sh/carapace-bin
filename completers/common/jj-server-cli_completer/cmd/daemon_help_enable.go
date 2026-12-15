package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemon_help_enableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable `jj-server-daemon` routing for local JJ Server commands",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemon_help_enableCmd).Standalone()

	daemon_helpCmd.AddCommand(daemon_help_enableCmd)
}
