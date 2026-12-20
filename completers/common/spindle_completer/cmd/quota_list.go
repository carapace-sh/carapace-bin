package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var quota_listCmd = &cobra.Command{
	Use:   "list",
	Short: "list all custom limits",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(quota_listCmd).Standalone()

	quota_listCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	quota_listCmd.Flags().BoolP("help", "h", false, "show help")
	quotaCmd.AddCommand(quota_listCmd)

	carapace.Gen(quota_listCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
