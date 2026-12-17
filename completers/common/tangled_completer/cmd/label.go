package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var labelCmd = &cobra.Command{
	Use:     "label",
	Short:   "Work with the labels of a repository",
	Aliases: []string{"labels"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(labelCmd).Standalone()

	labelCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	labelCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(labelCmd)
}
