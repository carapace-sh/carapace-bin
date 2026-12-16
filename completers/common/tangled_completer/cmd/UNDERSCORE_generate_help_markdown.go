package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var __generate_help_markdownCmd = &cobra.Command{
	Use:   "markdown",
	Short: "Write the command reference as Markdown",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(__generate_help_markdownCmd).Standalone()

	__generate_helpCmd.AddCommand(__generate_help_markdownCmd)
}
