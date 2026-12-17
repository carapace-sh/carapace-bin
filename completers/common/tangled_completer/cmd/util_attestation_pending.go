package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_attestation_pendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "List pending attestations",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_attestation_pendingCmd).Standalone()

	util_attestation_pendingCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	util_attestation_pendingCmd.Flags().BoolP("version", "V", false, "Print version")
	util_attestationCmd.AddCommand(util_attestation_pendingCmd)
}
