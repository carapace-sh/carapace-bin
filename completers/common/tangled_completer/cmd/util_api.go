package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Call an XRPC method on the appview and print the JSON response",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_apiCmd).Standalone()

	util_apiCmd.Flags().StringSliceP("field", "f", nil, "Query parameter for GET, or JSON field for POST (can be repeated)")
	util_apiCmd.Flags().BoolP("help", "h", false, "Print help")
	util_apiCmd.Flags().StringP("method", "X", "get", "HTTP method")
	util_apiCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(util_apiCmd).FlagCompletion(carapace.ActionMap{
		"method": carapace.ActionValues("get", "post"),
	})

	utilCmd.AddCommand(util_apiCmd)
}
