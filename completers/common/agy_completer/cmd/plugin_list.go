package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pluginListCmd = &cobra.Command{
	Use:   "list",
	Short: "List installed plugins",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pluginListCmd).Standalone()

	pluginListCmd.Flags().Bool("json", false, "Output in JSON format")

	pluginCmd.AddCommand(pluginListCmd)
}
