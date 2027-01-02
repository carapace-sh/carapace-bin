package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/net"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start a server on the specified port",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(serveCmd).Standalone()

	serveCmd.Flags().Bool("help", false, "Show command help")
	serveCmd.Flags().Bool("shadow", false, "Enable shadow mode")
	rootCmd.AddCommand(serveCmd)

	carapace.Gen(serveCmd).PositionalCompletion(
		net.ActionPorts(),
	)
}
