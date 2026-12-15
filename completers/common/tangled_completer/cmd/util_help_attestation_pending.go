package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_help_attestation_pendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "List attestations that are waiting to be written",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_help_attestation_pendingCmd).Standalone()

	util_help_attestationCmd.AddCommand(util_help_attestation_pendingCmd)
}
