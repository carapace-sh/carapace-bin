package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var mill_executor_revokeCmd = &cobra.Command{
	Use:   "revoke",
	Short: "revoke an executor's token",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executor_revokeCmd).Standalone()

	mill_executor_revokeCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	mill_executor_revokeCmd.Flags().BoolP("help", "h", false, "show help")
	mill_executorCmd.AddCommand(mill_executor_revokeCmd)

	carapace.Gen(mill_executor_revokeCmd).PositionalCompletion(
		action.ActionExecutors(mill_executor_revokeCmd),
	)

	carapace.Gen(mill_executor_revokeCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
