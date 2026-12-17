package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var micServeCmd = &cobra.Command{
	Use:     "mic-serve",
	GroupID: "integration",
	Short:   "Serve this machine's microphone to a CLI on another host",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(micServeCmd).Standalone()

	micServeCmd.Flags().String("addr", "127.0.0.1:4713", "Address to listen on; keep it on loopback")

	rootCmd.AddCommand(micServeCmd)
}
