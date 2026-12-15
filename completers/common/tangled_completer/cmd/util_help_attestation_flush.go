package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_help_attestation_flushCmd = &cobra.Command{
	Use:   "flush",
	Short: "Write pending attestations to your PDS",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_help_attestation_flushCmd).Standalone()

	util_help_attestationCmd.AddCommand(util_help_attestation_flushCmd)
}
