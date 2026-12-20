package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var mill_executor_addCmd = &cobra.Command{
	Use:   "add",
	Short: "register an executor with an existing token",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executor_addCmd).Standalone()

	mill_executor_addCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	mill_executor_addCmd.Flags().BoolP("help", "h", false, "show help")
	mill_executor_addCmd.Flags().StringSlice("label", nil, "authorized labels for this executor")
	mill_executor_addCmd.Flags().String("token-file", "", "file containing a token created by executor token generate")
	mill_executorCmd.AddCommand(mill_executor_addCmd)

	carapace.Gen(mill_executor_addCmd).PositionalCompletion(
		action.ActionExecutors(mill_executor_addCmd),
	)

	carapace.Gen(mill_executor_addCmd).FlagCompletion(carapace.ActionMap{
		"db":         carapace.ActionFiles(),
		"label":      action.ActionExecutorLabels(mill_executor_addCmd),
		"token-file": carapace.ActionFiles(),
	})
}
