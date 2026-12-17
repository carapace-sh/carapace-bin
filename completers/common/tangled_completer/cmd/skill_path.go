package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var skill_pathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the path to a copy of the skill on disk",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(skill_pathCmd).Standalone()

	skill_pathCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	skill_pathCmd.Flags().BoolP("version", "V", false, "Print version")
	skillCmd.AddCommand(skill_pathCmd)
}
