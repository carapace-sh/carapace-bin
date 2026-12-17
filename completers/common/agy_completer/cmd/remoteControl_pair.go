package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var remoteControlPairCmd = &cobra.Command{
	Use:   "pair",
	Short: "Generate a one-time pairing code and link (Business)",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(remoteControlPairCmd).Standalone()

	remoteControlPairCmd.Flags().Bool("no-qr", false, "Omit the QR code and print only the pairing code and link")

	remoteControlCmd.AddCommand(remoteControlPairCmd)
}
