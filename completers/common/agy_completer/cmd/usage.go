package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var usageCmd = &cobra.Command{
	Use:     "usage",
	GroupID: "configuration",
	Short:   "Show account quota usage",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(usageCmd).Standalone()

	usageCmd.Flags().Bool("json", false, "Shorthand for --output-format json")
	usageCmd.Flags().String("output-format", "", "Output format (text, json, stream-json)")

	rootCmd.AddCommand(usageCmd)

	carapace.Gen(usageCmd).FlagCompletion(carapace.ActionMap{
		"output-format": carapace.ActionValues("text", "json", "stream-json"),
	})
}
