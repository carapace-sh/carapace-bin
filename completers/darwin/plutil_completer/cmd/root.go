package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/style"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "plutil",
	Short: "property list utility",
	Long:  "https://keith.github.io/xcode-manpages/plutil.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().BoolS("append", "append", false, "Append the value to an array")
	rootCmd.Flags().BoolS("array", "array", false, "Use an empty array")
	rootCmd.Flags().StringS("bool", "bool", "", "Use a Boolean value")
	rootCmd.Flags().StringS("convert", "convert", "", "Convert the property list to the given format")
	rootCmd.Flags().StringS("create", "create", "", "Create an empty property list")
	rootCmd.Flags().StringS("data", "data", "", "Use base64-encoded data")
	rootCmd.Flags().StringS("date", "date", "", "Use a date in XML property list format")
	rootCmd.Flags().BoolS("dictionary", "dictionary", false, "Use an empty dictionary")
	rootCmd.Flags().StringS("e", "e", "", "Set the output file extension")
	rootCmd.Flags().StringS("expect", "expect", "", "Require the value at the key path to have this type")
	rootCmd.Flags().StringArrayS("extract", "extract", nil, "Extract the value at a key path in the given format")
	rootCmd.Flags().StringS("float", "float", "", "Use a floating-point value")
	rootCmd.Flags().BoolS("header", "header", false, "Create a header when converting to Objective-C")
	rootCmd.Flags().BoolS("help", "help", false, "Display usage information")
	rootCmd.Flags().StringS("insert", "insert", "", "Insert a value at a key path")
	rootCmd.Flags().StringS("integer", "integer", "", "Use an integer value")
	rootCmd.Flags().StringS("json", "json", "", "Use a JSON fragment")
	rootCmd.Flags().BoolS("lint", "lint", false, "Check property list syntax")
	rootCmd.Flags().BoolS("n", "n", false, "Omit the trailing newline")
	rootCmd.Flags().StringS("o", "o", "", "Specify the output file")
	rootCmd.Flags().BoolS("p", "p", false, "Print a human-readable representation")
	rootCmd.Flags().BoolS("r", "r", false, "Pretty-print JSON output")
	rootCmd.Flags().StringS("remove", "remove", "", "Remove the value at a key path")
	rootCmd.Flags().StringS("replace", "replace", "", "Replace the value at a key path")
	rootCmd.Flags().BoolS("s", "s", false, "Be silent on success")
	rootCmd.Flags().StringS("string", "string", "", "Use a string value")
	rootCmd.Flags().StringS("type", "type", "", "Print the type of the value at a key path")
	rootCmd.Flags().StringS("xml", "xml", "", "Use an XML property list fragment")

	rootCmd.Flag("extract").Nargs = 2

	formats := carapace.ActionValues("binary1", "json", "objc", "swift", "xml1").StyleF(style.ForKeyword)
	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"bool":    carapace.ActionValues("YES", "NO", "true", "false"),
		"convert": formats,
		"create":  formats,
		"expect":  carapace.ActionValues("array", "bool", "data", "date", "dictionary", "float", "integer", "string").StyleF(style.ForKeyword),
		"extract": carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if len(c.Parts) == 1 {
				return carapace.ActionValues("binary1", "json", "raw", "xml1").StyleF(style.ForKeyword)
			}
			return carapace.ActionValues()
		}),
		"o": carapace.ActionFiles(),
	})

	carapace.Gen(rootCmd).PositionalAnyCompletion(carapace.ActionFiles())
}
