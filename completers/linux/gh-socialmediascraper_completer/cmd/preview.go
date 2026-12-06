package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/completers/linux/gh-socialmediascraper_completer/cmd/action"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var previewCmd = &cobra.Command{
	Use:   "preview",
	Short: "Preview a local request plan from a caller-owned JSON file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(previewCmd).Standalone()
	previewCmd.Flags().String("operation", "", "Exact operation identifier (required)")
	previewCmd.Flags().String("parameters-file", "", "Regular UTF-8 JSON object file, at most 64 KiB (required)")
	previewCmd.Flags().VisitAll(func(flag *pflag.Flag) { flag.ArgumentStyle = pflag.AcceptNext })
	previewCmd.MarkFlagRequired("operation")
	previewCmd.MarkFlagRequired("parameters-file")
	rootCmd.AddCommand(previewCmd)
	carapace.Gen(previewCmd).FlagCompletion(carapace.ActionMap{
		"operation":       action.ActionOperations(),
		"parameters-file": carapace.ActionFiles(),
	})
}
