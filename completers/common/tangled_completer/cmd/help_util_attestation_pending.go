package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_util_attestation_pendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "List attestations that are waiting to be written",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_util_attestation_pendingCmd).Standalone()

	help_util_attestationCmd.AddCommand(help_util_attestation_pendingCmd)
}
