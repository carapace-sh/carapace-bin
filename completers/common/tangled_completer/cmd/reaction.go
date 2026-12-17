package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var reactionCmd = &cobra.Command{
	Use:     "reaction",
	Short:   "Work with reactions",
	Aliases: []string{"reactions"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reactionCmd).Standalone()

	reactionCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	reactionCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(reactionCmd)
}
