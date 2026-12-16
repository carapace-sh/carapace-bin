package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_util_eventCmd = &cobra.Command{
	Use:   "event",
	Short: "Work with record events",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_util_eventCmd).Standalone()

	help_utilCmd.AddCommand(help_util_eventCmd)
}
