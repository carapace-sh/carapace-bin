package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_help_attestationCmd = &cobra.Command{
	Use:   "attestation",
	Short: "Work with pending attestations",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_help_attestationCmd).Standalone()

	util_helpCmd.AddCommand(util_help_attestationCmd)
}
