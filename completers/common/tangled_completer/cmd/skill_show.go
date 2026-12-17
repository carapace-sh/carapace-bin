package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var skill_showCmd = &cobra.Command{
	Use:   "show",
	Short: "Print the skill",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(skill_showCmd).Standalone()

	skill_showCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	skill_showCmd.Flags().BoolP("version", "V", false, "Print version")
	skillCmd.AddCommand(skill_showCmd)
}
