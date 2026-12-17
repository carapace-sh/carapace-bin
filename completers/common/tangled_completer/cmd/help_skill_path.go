package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_skill_pathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the path to a copy of the skill on disk",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_skill_pathCmd).Standalone()

	help_skillCmd.AddCommand(help_skill_pathCmd)
}
