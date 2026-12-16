package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help___generateCmd = &cobra.Command{
	Use:    "__generate",
	Short:  "Generate man pages, completions and docs",
	Hidden: true,
	Run:    func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help___generateCmd).Standalone()

	helpCmd.AddCommand(help___generateCmd)
}
