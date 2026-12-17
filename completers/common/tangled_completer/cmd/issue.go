package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issueCmd = &cobra.Command{
	Use:     "issue",
	Short:   "Work with issues",
	Aliases: []string{"issues"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issueCmd).Standalone()

	issueCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issueCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(issueCmd)
}
