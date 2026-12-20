package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var mill_executorCmd = &cobra.Command{
	Use:   "executor",
	Short: "manage executors allowed to join this mill",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executorCmd).Standalone()

	mill_executorCmd.Flags().BoolP("help", "h", false, "show help")
	millCmd.AddCommand(mill_executorCmd)
}
