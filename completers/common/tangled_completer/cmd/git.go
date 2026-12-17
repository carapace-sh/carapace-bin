package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var gitCmd = &cobra.Command{
	Use:    "git",
	Short:  "Commands for git to run",
	Hidden: true,
	Run:    func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(gitCmd).Standalone()

	gitCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	gitCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(gitCmd)
}
