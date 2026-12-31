package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pluginValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate a plugin",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pluginValidateCmd).Standalone()

	pluginValidateCmd.Flags().Bool("json", false, "Print the report as JSON")
	pluginValidateCmd.Flags().Bool("strict", false, "Also fail on warnings")

	pluginCmd.AddCommand(pluginValidateCmd)

	carapace.Gen(pluginValidateCmd).PositionalCompletion(
		carapace.ActionFiles(".zip", ".json"),
	)
}
