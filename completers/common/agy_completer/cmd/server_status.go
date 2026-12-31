package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var serverStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the shared local CLI server's status",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(serverStatusCmd).Standalone()
	serverCmd.AddCommand(serverStatusCmd)
}
