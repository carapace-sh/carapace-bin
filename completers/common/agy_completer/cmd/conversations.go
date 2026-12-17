package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var conversationsCmd = &cobra.Command{
	Use:     "conversations",
	GroupID: "engine",
	Short:   "Manage saved conversations (list, clean, compact)",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(conversationsCmd).Standalone()
	rootCmd.AddCommand(conversationsCmd)
}
