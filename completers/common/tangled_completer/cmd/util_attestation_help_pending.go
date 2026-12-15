package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_attestation_help_pendingCmd = &cobra.Command{
	Use:   "pending",
	Short: "List attestations that are waiting to be written",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_attestation_help_pendingCmd).Standalone()

	util_attestation_helpCmd.AddCommand(util_attestation_help_pendingCmd)
}
