package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pbpaste",
	Short: "provide pasting from the pasteboard",
	Long:  "https://keith.github.io/xcode-manpages/pbpaste.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringS("Prefer", "Prefer", "", "Preferred data type: txt, rtf, or ps")
	rootCmd.Flags().BoolS("help", "help", false, "Display usage information")
	rootCmd.Flags().StringS("pboard", "pboard", "", "Specify pasteboard: general, ruler, find, or font")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"Prefer": carapace.ActionValues("ps", "rtf", "txt"),
		"pboard": carapace.ActionValues("find", "font", "general", "ruler"),
	})
}
