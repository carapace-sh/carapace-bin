package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var artifactCmd = &cobra.Command{
	Use:     "artifact",
	Short:   "Work with artifacts",
	Aliases: []string{"artifacts"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(artifactCmd).Standalone()

	artifactCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	artifactCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(artifactCmd)
}
