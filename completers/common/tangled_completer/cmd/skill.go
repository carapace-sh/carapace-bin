package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var skillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Print the agent skill for this version of tangled",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(skillCmd).Standalone()

	skillCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	skillCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(skillCmd)
}
