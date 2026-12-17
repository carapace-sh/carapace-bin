package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var skill_help_showCmd = &cobra.Command{
	Use:   "show",
	Short: "Print the skill",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(skill_help_showCmd).Standalone()

	skill_helpCmd.AddCommand(skill_help_showCmd)
}
