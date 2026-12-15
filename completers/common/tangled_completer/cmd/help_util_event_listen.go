package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_util_event_listenCmd = &cobra.Command{
	Use:   "listen",
	Short: "Print the repository's live record events as JSON, one per line",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_util_event_listenCmd).Standalone()

	help_util_eventCmd.AddCommand(help_util_event_listenCmd)
}
