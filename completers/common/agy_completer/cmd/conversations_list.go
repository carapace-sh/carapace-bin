package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var conversationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List saved conversations and disk usage",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(conversationsListCmd).Standalone()

	conversationsListCmd.Flags().String("limit", "20", "Maximum conversations to show (0 for all)")
	conversationsListCmd.Flags().String("sort", "size", "Sort order: size or age")

	conversationsCmd.AddCommand(conversationsListCmd)

	carapace.Gen(conversationsListCmd).FlagCompletion(carapace.ActionMap{
		"sort": carapace.ActionValues("size", "age"),
	})
}
