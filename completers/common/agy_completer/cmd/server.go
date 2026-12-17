package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:     "server",
	GroupID: "engine",
	Short:   "Manage the shared local CLI server (start, status, stop, restart, run)",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(serverCmd).Standalone()
	rootCmd.AddCommand(serverCmd)
}
