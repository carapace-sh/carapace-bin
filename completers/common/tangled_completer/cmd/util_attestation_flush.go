package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_attestation_flushCmd = &cobra.Command{
	Use:   "flush",
	Short: "Write pending attestations to your PDS",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_attestation_flushCmd).Standalone()

	util_attestation_flushCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	util_attestation_flushCmd.Flags().BoolP("version", "V", false, "Print version")
	util_attestationCmd.AddCommand(util_attestation_flushCmd)
}
