package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var skill_help_pathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the path to a copy of the skill on disk",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(skill_help_pathCmd).Standalone()

	skill_helpCmd.AddCommand(skill_help_pathCmd)
}
