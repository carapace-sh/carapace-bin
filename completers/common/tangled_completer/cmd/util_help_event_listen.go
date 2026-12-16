package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_help_event_listenCmd = &cobra.Command{
	Use:   "listen",
	Short: "Print the repository's live record events as JSON, one per line",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_help_event_listenCmd).Standalone()

	util_help_eventCmd.AddCommand(util_help_event_listenCmd)
}
