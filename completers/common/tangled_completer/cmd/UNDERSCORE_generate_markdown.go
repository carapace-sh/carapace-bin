package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var __generate_markdownCmd = &cobra.Command{
	Use:   "markdown",
	Short: "Write the command reference as Markdown",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(__generate_markdownCmd).Standalone()

	__generate_markdownCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	__generate_markdownCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(__generate_markdownCmd).PositionalCompletion(
		carapace.ActionFiles(),
	)

	__generateCmd.AddCommand(__generate_markdownCmd)
}
