package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var mill_executor_resetCursorCmd = &cobra.Command{
	Use:   "reset-cursor",
	Short: "reset the mill's acked stream position for an executor after mill state loss; takes effect on the executor's next reconnect",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executor_resetCursorCmd).Standalone()

	mill_executor_resetCursorCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	mill_executor_resetCursorCmd.Flags().BoolP("help", "h", false, "show help")
	mill_executor_resetCursorCmd.Flags().Uint("to", 0, "skip forward to this acked seqno instead of forgetting everything; events at or below it are treated as applied (accepts their loss)")
	mill_executorCmd.AddCommand(mill_executor_resetCursorCmd)

	carapace.Gen(mill_executor_resetCursorCmd).PositionalCompletion(
		action.ActionExecutors(mill_executor_resetCursorCmd),
	)

	carapace.Gen(mill_executor_resetCursorCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
