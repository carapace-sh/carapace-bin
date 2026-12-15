package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_event_help_listenCmd = &cobra.Command{
	Use:   "listen",
	Short: "Print the repository's live record events as JSON, one per line",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_event_help_listenCmd).Standalone()

	util_event_helpCmd.AddCommand(util_event_help_listenCmd)
}
