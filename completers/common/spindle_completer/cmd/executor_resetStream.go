package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var executor_resetStreamCmd = &cobra.Command{
	Use:   "reset-stream",
	Short: "wipe the outbox and start a fresh stream epoch, for when the mill has lost this executor's acked position; restart the executor service afterwards",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(executor_resetStreamCmd).Standalone()

	executor_resetStreamCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	executor_resetStreamCmd.Flags().BoolP("help", "h", false, "show help")
	executorCmd.AddCommand(executor_resetStreamCmd)

	carapace.Gen(executor_resetStreamCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
