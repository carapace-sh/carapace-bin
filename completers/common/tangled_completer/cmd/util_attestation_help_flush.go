package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_attestation_help_flushCmd = &cobra.Command{
	Use:   "flush",
	Short: "Write pending attestations to your PDS",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_attestation_help_flushCmd).Standalone()

	util_attestation_helpCmd.AddCommand(util_attestation_help_flushCmd)
}
