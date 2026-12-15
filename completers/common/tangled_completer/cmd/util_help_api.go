package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_help_apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Call an XRPC method on the appview and print the JSON response",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_help_apiCmd).Standalone()

	util_helpCmd.AddCommand(util_help_apiCmd)
}
