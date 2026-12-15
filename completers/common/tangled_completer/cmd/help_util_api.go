package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_util_apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Call an XRPC method on the appview and print the JSON response",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_util_apiCmd).Standalone()

	help_utilCmd.AddCommand(help_util_apiCmd)
}
