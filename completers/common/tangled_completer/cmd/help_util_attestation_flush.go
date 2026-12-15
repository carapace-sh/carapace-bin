package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_util_attestation_flushCmd = &cobra.Command{
	Use:   "flush",
	Short: "Write pending attestations to your PDS",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_util_attestation_flushCmd).Standalone()

	help_util_attestationCmd.AddCommand(help_util_attestation_flushCmd)
}
