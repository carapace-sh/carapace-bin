package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var commentCmd = &cobra.Command{
	Use:     "comment",
	Short:   "Work with comments",
	Aliases: []string{"comments"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(commentCmd).Standalone()

	commentCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	commentCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(commentCmd)
}
