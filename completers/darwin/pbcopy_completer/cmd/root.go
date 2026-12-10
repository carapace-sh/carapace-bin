package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pbcopy",
	Short: "provide copying to the pasteboard",
	Long:  "https://keith.github.io/xcode-manpages/pbcopy.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().BoolS("help", "help", false, "Display usage information")
	rootCmd.Flags().StringS("pboard", "pboard", "", "Specify pasteboard: general, ruler, find, or font")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"pboard": carapace.ActionValues("find", "font", "general", "ruler"),
	})
}
