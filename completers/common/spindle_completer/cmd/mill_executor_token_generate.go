package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var mill_executor_token_generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "generate and store an executor token",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(mill_executor_token_generateCmd).Standalone()

	mill_executor_token_generateCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	mill_executor_token_generateCmd.Flags().BoolP("help", "h", false, "show help")
	mill_executor_token_generateCmd.Flags().Duration("ttl", 0, "token lifetime (e.g. 720h); omit for no expiry")
	mill_executor_tokenCmd.AddCommand(mill_executor_token_generateCmd)

	carapace.Gen(mill_executor_token_generateCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
	})
}
