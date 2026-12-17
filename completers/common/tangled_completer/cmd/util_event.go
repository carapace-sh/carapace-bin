package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_eventCmd = &cobra.Command{
	Use:     "event",
	Short:   "Work with record events",
	Aliases: []string{"events"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_eventCmd).Standalone()

	util_eventCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	util_eventCmd.Flags().BoolP("version", "V", false, "Print version")
	utilCmd.AddCommand(util_eventCmd)
}
