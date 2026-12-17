package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var __generateCmd = &cobra.Command{
	Use:    "__generate",
	Short:  "Generate man pages, completions and docs",
	Hidden: true,
	Run:    func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(__generateCmd).Standalone()

	__generateCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	__generateCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(__generateCmd)
}
