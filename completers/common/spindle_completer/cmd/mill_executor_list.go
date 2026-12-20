package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var mill_executor_listCmd = &cobra.Command{
	Use:   "list",
	Short: "list registered executors",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executor_listCmd).Standalone()

	mill_executor_listCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	mill_executor_listCmd.Flags().BoolP("help", "h", false, "show help")
	mill_executorCmd.AddCommand(mill_executor_listCmd)

	carapace.Gen(mill_executor_listCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
