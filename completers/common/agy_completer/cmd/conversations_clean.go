package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/agy"
	"github.com/spf13/cobra"
)

var conversationsCleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Delete old or specific saved conversations",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(conversationsCleanCmd).Standalone()

	conversationsCleanCmd.Flags().Bool("dry-run", false, "Preview matched conversations without modifying disk")
	conversationsCleanCmd.Flags().String("keep-recent", "0", "Always keep the N most recently modified conversations")
	conversationsCleanCmd.Flags().String("min-size", "", "Match conversations at least this size (e.g. 50MB, 1GB)")
	conversationsCleanCmd.Flags().String("older-than", "", "Match conversations older than duration (e.g. 30d, 2w, 24h)")
	conversationsCleanCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")

	conversationsCmd.AddCommand(conversationsCleanCmd)

	carapace.Gen(conversationsCleanCmd).PositionalAnyCompletion(
		agy.ActionConversations().FilterArgs(),
	)
}
