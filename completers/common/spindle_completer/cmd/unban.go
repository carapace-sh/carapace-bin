package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var unbanCmd = &cobra.Command{
	Use:   "unban",
	Short: "unban a repo or user",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(unbanCmd).Standalone()

	unbanCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	unbanCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(unbanCmd)

	carapace.Gen(unbanCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})

	carapace.Gen(unbanCmd).PositionalCompletion(
		action.ActionDids(unbanCmd),
	)
}
