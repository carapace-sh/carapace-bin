package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var inviteCmd = &cobra.Command{
	Use:   "invite",
	Short: "mint a single use invite code that puts whoever redeems it on the allow-list",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(inviteCmd).Standalone()

	inviteCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	inviteCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(inviteCmd)

	carapace.Gen(inviteCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
