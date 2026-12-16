package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var secretCmd = &cobra.Command{
	Use:     "secret",
	Short:   "Work with CI secrets",
	Aliases: []string{"secrets"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(secretCmd).Standalone()

	secretCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	secretCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(secretCmd)
}
