package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var preflightCmd = &cobra.Command{
	Use:   "preflight [source]",
	Short: "Inspect one prompt plus explicit context before an agent sees it",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(preflightCmd).Standalone()

	preflightCmd.Flags().String("apply", "", "apply one correction in memory")
	preflightCmd.Flags().String("context", "", "read a context contract from JSON")
	preflightCmd.Flags().StringP("format", "f", "terminal", "set the output format")
	preflightCmd.Flags().Bool("include-snippets", false, "include raw evidence and diffs")
	preflightCmd.Flags().String("language", "", "declare the prompt language")
	preflightCmd.Flags().String("override", "", "record an override for one finding")
	preflightCmd.Flags().String("reason", "", "provide a reason for the override")
	rootCmd.AddCommand(preflightCmd)

	carapace.Gen(preflightCmd).FlagCompletion(carapace.ActionMap{
		"context":  carapace.ActionFiles(),
		"format":   carapace.ActionValues("json", "terminal"),
		"language": carapace.ActionValues("en"),
	})

	carapace.Gen(preflightCmd).PositionalCompletion(
		carapace.Batch(
			carapace.ActionValues("-"),
			carapace.ActionFiles(),
		).ToA(),
	)
	carapace.Gen(preflightCmd).DashAnyCompletion(
		carapace.ActionPositional(preflightCmd),
	)
}
