package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var allowlist_addCmd = &cobra.Command{
	Use:   "add",
	Short: "let a user run ci on this spindle",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(allowlist_addCmd).Standalone()

	allowlist_addCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	allowlist_addCmd.Flags().BoolP("help", "h", false, "show help")
	allowlistCmd.AddCommand(allowlist_addCmd)

	carapace.Gen(allowlist_addCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})

	carapace.Gen(allowlist_addCmd).PositionalCompletion(
		action.ActionDids(allowlist_addCmd),
	)
}
