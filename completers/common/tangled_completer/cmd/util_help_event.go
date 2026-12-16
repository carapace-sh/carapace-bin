package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_help_eventCmd = &cobra.Command{
	Use:   "event",
	Short: "Work with record events",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_help_eventCmd).Standalone()

	util_helpCmd.AddCommand(util_help_eventCmd)
}
