package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help___generate_markdownCmd = &cobra.Command{
	Use:   "markdown",
	Short: "Write the command reference as Markdown",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help___generate_markdownCmd).Standalone()

	help___generateCmd.AddCommand(help___generate_markdownCmd)
}
