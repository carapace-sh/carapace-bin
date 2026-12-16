package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help___generate_manCmd = &cobra.Command{
	Use:   "man",
	Short: "Write man pages into a directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help___generate_manCmd).Standalone()

	help___generateCmd.AddCommand(help___generate_manCmd)
}
