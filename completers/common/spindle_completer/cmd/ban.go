package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var banCmd = &cobra.Command{
	Use:   "ban",
	Short: "ban a repo or user and wipe their existing data on next startup",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(banCmd).Standalone()

	banCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	banCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(banCmd)

	carapace.Gen(banCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})

	carapace.Gen(banCmd).PositionalCompletion(
		action.ActionDids(banCmd),
	)
}
