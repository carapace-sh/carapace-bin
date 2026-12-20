package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var allowlist_listCmd = &cobra.Command{
	Use:   "list",
	Short: "list the allow-list",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(allowlist_listCmd).Standalone()

	allowlist_listCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	allowlist_listCmd.Flags().BoolP("help", "h", false, "show help")
	allowlistCmd.AddCommand(allowlist_listCmd)

	carapace.Gen(allowlist_listCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
