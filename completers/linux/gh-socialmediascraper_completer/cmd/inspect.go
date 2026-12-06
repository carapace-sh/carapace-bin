package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/completers/linux/gh-socialmediascraper_completer/cmd/action"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var inspectCmd = &cobra.Command{
	Use:   "inspect",
	Short: "Inspect operation inputs in the dated offline catalog",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(inspectCmd).Standalone()
	inspectCmd.Flags().String("operation", "", "Exact operation identifier (required)")
	inspectCmd.Flag("operation").ArgumentStyle = pflag.AcceptNext
	inspectCmd.MarkFlagRequired("operation")
	rootCmd.AddCommand(inspectCmd)
	carapace.Gen(inspectCmd).FlagCompletion(carapace.ActionMap{
		"operation": action.ActionOperations(),
	})
}
