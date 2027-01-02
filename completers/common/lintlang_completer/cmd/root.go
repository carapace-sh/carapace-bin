package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "lintlang",
	Short: "Static checks for agent instructions, prompts and tools",
	Long:  "https://lintlang.ai/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.PersistentFlags().BoolP("help", "h", false, "show help")
	rootCmd.Flags().Bool("version", false, "show the version")
}
