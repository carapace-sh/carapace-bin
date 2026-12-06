package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search the dated offline operation catalog",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(searchCmd).Standalone()
	searchCmd.Flags().Int("limit", 5, "Maximum results (1 to 20)")
	searchCmd.Flags().String("query", "", "Search text (required)")
	searchCmd.Flags().VisitAll(func(flag *pflag.Flag) { flag.ArgumentStyle = pflag.AcceptNext })
	searchCmd.MarkFlagRequired("query")
	rootCmd.AddCommand(searchCmd)
	carapace.Gen(searchCmd).FlagCompletion(carapace.ActionMap{
		"limit": carapace.ActionValues("1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20"),
		"query": carapace.ActionMessage("Enter literal search text (1 to 200 characters)"),
	})
}
