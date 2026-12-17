package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_skill_showCmd = &cobra.Command{
	Use:   "show",
	Short: "Print the skill",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_skill_showCmd).Standalone()

	help_skillCmd.AddCommand(help_skill_showCmd)
}
