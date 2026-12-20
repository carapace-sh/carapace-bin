package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var allowlist_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "take a user off the allow-list",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(allowlist_removeCmd).Standalone()

	allowlist_removeCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	allowlist_removeCmd.Flags().BoolP("help", "h", false, "show help")
	allowlistCmd.AddCommand(allowlist_removeCmd)

	carapace.Gen(allowlist_removeCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})

	carapace.Gen(allowlist_removeCmd).PositionalCompletion(
		action.ActionDids(allowlist_removeCmd),
	)
}
