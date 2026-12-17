package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_attestationCmd = &cobra.Command{
	Use:     "attestation",
	Short:   "Work with pending attestations",
	Aliases: []string{"attest", "attestations"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_attestationCmd).Standalone()

	util_attestationCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	util_attestationCmd.Flags().BoolP("version", "V", false, "Print version")
	utilCmd.AddCommand(util_attestationCmd)
}
