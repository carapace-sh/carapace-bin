package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var __generate_help_manCmd = &cobra.Command{
	Use:   "man",
	Short: "Write man pages into a directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(__generate_help_manCmd).Standalone()

	__generate_helpCmd.AddCommand(__generate_help_manCmd)
}
