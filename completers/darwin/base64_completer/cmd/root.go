package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "base64",
	Short: "encode and decode using Base64 representation",
	Long:  "https://keith.github.io/xcode-manpages/base64.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().BoolS("D", "D", false, "Decode input (same as -d)")
	rootCmd.Flags().StringP("break", "b", "", "Break encoded lines at count characters")
	rootCmd.Flags().BoolP("decode", "d", false, "Decode input")
	rootCmd.Flags().BoolP("help", "h", false, "Display help")
	rootCmd.Flags().StringP("input", "i", "", "Input file")
	rootCmd.Flags().StringP("output", "o", "", "Output file")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"input":  carapace.ActionFiles(),
		"output": carapace.ActionFiles(),
	})
}
