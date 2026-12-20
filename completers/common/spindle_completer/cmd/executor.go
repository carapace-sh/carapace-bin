package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var executorCmd = &cobra.Command{
	Use:   "executor",
	Short: "executor host administration",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(executorCmd).Standalone()

	executorCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(executorCmd)
}
