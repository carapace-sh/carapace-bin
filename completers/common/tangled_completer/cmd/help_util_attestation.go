package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_util_attestationCmd = &cobra.Command{
	Use:   "attestation",
	Short: "Work with pending attestations",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_util_attestationCmd).Standalone()

	help_utilCmd.AddCommand(help_util_attestationCmd)
}
