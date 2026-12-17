package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var serverStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the shared local CLI server in the background",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(serverStartCmd).Standalone()
	serverCmd.AddCommand(serverStartCmd)
}
