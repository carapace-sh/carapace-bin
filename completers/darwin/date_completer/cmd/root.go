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

	rootCmd.Flags().StringS("adjust", "v", "", "Adjust (add or subtract) the specified value from the current date")
	rootCmd.Flags().StringS("format", "f", "", "Use fmt as the format string to parse the input (with -j)")
	rootCmd.Flags().StringS("iso-8601", "I", "", "Output date/time in ISO 8601 format")
	rootCmd.Flags().BoolS("j", "j", false, "Do not try to set the date")
	rootCmd.Flags().BoolS("no-adjust", "n", false, "Ignored for compatibility")
	rootCmd.Flags().StringS("reference", "r", "", "Print the date and time for epoch seconds or a file's modification time")
	rootCmd.Flags().BoolS("rfc-2822", "R", false, "Output date and time in RFC 2822 format")
	rootCmd.Flags().BoolS("utc", "u", false, "Display or set the date in UTC (Coordinated Universal) time")
	rootCmd.Flags().StringS("zone", "z", "", "Display the date in the specified time zone")

	rootCmd.Flag("iso-8601").NoOptDefVal = "date"
	rootCmd.Flag("iso-8601").OptargDelimiter = pflag.DelimiterDisabled

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"iso-8601":  carapace.ActionValues("date", "hours", "minutes", "ns", "seconds"),
		"reference": carapace.ActionFiles(),
	})

	carapace.Gen(rootCmd).PositionalCompletion(
		carapace.ActionValues().Prefix("+"),
	)
}
