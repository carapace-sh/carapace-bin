package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pullCmd = &cobra.Command{
	Use:     "pull",
	Short:   "Work with pull requests",
	Aliases: []string{"pr", "pulls", "prs"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pullCmd).Standalone()

	pullCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pullCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(pullCmd)
}
