package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var quota_usageCmd = &cobra.Command{
	Use:   "usage",
	Short: "show usage against limits for every repo and user",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(quota_usageCmd).Standalone()

	quota_usageCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	quota_usageCmd.Flags().BoolP("help", "h", false, "show help")
	quotaCmd.AddCommand(quota_usageCmd)

	carapace.Gen(quota_usageCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
