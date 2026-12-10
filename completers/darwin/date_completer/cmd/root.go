package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var rootCmd = &cobra.Command{
	Use:   "date",
	Short: "display or set date and time",
	Long:  "https://keith.github.io/xcode-manpages/date.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringS("v", "v", "", "Adjust (add or subtract) the specified value from the current date")
	rootCmd.Flags().StringS("f", "f", "", "Use fmt as the format string to parse the input (with -j)")
	rootCmd.Flags().StringS("I", "I", "", "Output date/time in ISO 8601 format")
	rootCmd.Flags().BoolS("j", "j", false, "Do not try to set the date")
	rootCmd.Flags().BoolS("n", "n", false, "Ignored for compatibility")
	rootCmd.Flags().StringS("r", "r", "", "Print the date and time for epoch seconds or a file's modification time")
	rootCmd.Flags().BoolS("R", "R", false, "Output date and time in RFC 2822 format")
	rootCmd.Flags().BoolS("u", "u", false, "Display or set the date in UTC (Coordinated Universal) time")
	rootCmd.Flags().StringS("z", "z", "", "Display the date in the specified time zone")

	rootCmd.Flag("I").NoOptDefVal = "date"
	rootCmd.Flag("I").OptargDelimiter = pflag.DelimiterDisabled

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"I": carapace.ActionValues("date", "hours", "minutes", "ns", "seconds"),
		"r": carapace.ActionFiles(),
	})

	carapace.Gen(rootCmd).PositionalCompletion(
		carapace.ActionValues().Prefix("+"),
	)
}
