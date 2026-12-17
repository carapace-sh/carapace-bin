package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var __generate_manCmd = &cobra.Command{
	Use:   "man",
	Short: "Write man pages into a directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(__generate_manCmd).Standalone()

	__generate_manCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	__generate_manCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(__generate_manCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)

	__generateCmd.AddCommand(__generate_manCmd)
}
