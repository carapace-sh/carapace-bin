package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var mill_executor_tokenCmd = &cobra.Command{
	Use:   "token",
	Short: "manage executor credentials",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executor_tokenCmd).Standalone()

	mill_executor_tokenCmd.Flags().BoolP("help", "h", false, "show help")
	mill_executorCmd.AddCommand(mill_executor_tokenCmd)
}
