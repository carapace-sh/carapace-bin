package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var bansCmd = &cobra.Command{
	Use:   "bans",
	Short: "list all bans",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(bansCmd).Standalone()

	bansCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	bansCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(bansCmd)

	carapace.Gen(bansCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
