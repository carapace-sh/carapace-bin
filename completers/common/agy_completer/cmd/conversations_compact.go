package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/agy"
	"github.com/spf13/cobra"
)

var conversationsCompactCmd = &cobra.Command{
	Use:   "compact",
	Short: "Shrink idle conversations, keeping the originals as backups",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(conversationsCompactCmd).Standalone()

	conversationsCompactCmd.Flags().Bool("delete-backups", false, "Delete pre-compact backups (all, or only the given IDs)")
	conversationsCompactCmd.Flags().Bool("dry-run", false, "Preview matched conversations without modifying disk")
	conversationsCompactCmd.Flags().Bool("undo", false, "Restore the given conversations from their pre-compact backups")
	conversationsCompactCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")

	conversationsCmd.AddCommand(conversationsCompactCmd)

	carapace.Gen(conversationsCompactCmd).PositionalAnyCompletion(
		agy.ActionConversations().FilterArgs(),
	)
}
