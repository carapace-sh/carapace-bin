package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jq/pkg/actions/tools/jq"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jq",
	Short: "Command-line JSON processor",
	Long:  "https://stedolan.github.io/jq/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringS("L", "L", "", "prepend a directory to the module search path")
	rootCmd.Flags().StringArray("arg", nil, "pre-set a variable to a string")
	rootCmd.Flags().StringArray("argjson", nil, "pre-set a variable to an object")
	rootCmd.Flags().Bool("args", false, "remaining arguments are string arguments, not files")
	rootCmd.Flags().BoolP("ascii-output", "a", false, "restrict output to ASCII")
	rootCmd.Flags().BoolP("binary", "b", false, "force binary mode on Windows")
	rootCmd.Flags().Bool("build-configuration", false, "output the build configuration of jq and exit")
	rootCmd.Flags().BoolP("color-output", "C", false, "output in color")
	rootCmd.Flags().BoolP("compact-output", "c", false, "don't pretty-print")
	rootCmd.Flags().BoolP("exit-status", "e", false, "report \"false\" and \"null\" results via exit code")
	rootCmd.Flags().StringP("from-file", "f", "", "read filter from file")
	rootCmd.Flags().String("indent", "", "indent output using given number of spaces")
	rootCmd.Flags().BoolP("join-output", "j", false, "like -r, without newlines between outputs")
	rootCmd.Flags().Bool("jsonargs", false, "remaining arguments are JSON arguments, not files")
	rootCmd.Flags().String("library-path", "", "prepend a directory to the module search path")
	rootCmd.Flags().BoolP("monochrome-output", "M", false, "output without color")
	rootCmd.Flags().BoolP("null-input", "n", false, "input is ignored")
	rootCmd.Flags().BoolP("raw-input", "R", false, "consider each input line as a JSON strings")
	rootCmd.Flags().BoolP("raw-output", "r", false, "don't JSON-quote output if it's a string")
	rootCmd.Flags().Bool("raw-output0", false, "like -r but print NUL instead of newline after each output")
	rootCmd.Flags().StringArray("rawfile", nil, "pre-set a variable to the contents of a file")
	rootCmd.Flags().Bool("seq", false, "use application/json-seq ASCII RS/LF scheme in input and output")
	rootCmd.Flags().BoolP("slurp", "s", false, "join input JSON objects to array before filtering")
	rootCmd.Flags().StringArray("slurpfile", nil, "pre-set a variable to an array of JSON texts read from a file")
	rootCmd.Flags().BoolP("sort-keys", "S", false, "output object keys in sorted order")
	rootCmd.Flags().Bool("stream", false, "parse input streamily (changes output)")
	rootCmd.Flags().Bool("stream-errors", false, "like --stream, but invalid JSON inputs yield array values")
	rootCmd.Flags().Bool("tab", false, "indent output using TAB characters")
	rootCmd.Flags().Bool("unbuffered", false, "flush output after each JSON object")
	rootCmd.Flags().Bool("version", false, "output jq's version number")

	rootCmd.Flag("arg").Nargs = 2
	rootCmd.Flag("argjson").Nargs = 2
	rootCmd.Flag("rawfile").Nargs = 2
	rootCmd.Flag("slurpfile").Nargs = 2

	bindingFile := carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		if len(c.Parts) == 1 {
			return carapace.ActionFiles()
		}
		return carapace.ActionValues()
	})

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"L":            carapace.ActionDirectories(),
		"from-file":    carapace.ActionFiles(),
		"library-path": carapace.ActionDirectories(),
		"rawfile":      bindingFile,
		"slurpfile":    bindingFile,
	})

	carapace.Gen(rootCmd).PositionalCompletion(
		jq.ActionFilters(),
	)

	carapace.Gen(rootCmd).PositionalAnyCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if rootCmd.Flag("args").Changed || rootCmd.Flag("jsonargs").Changed {
				return carapace.ActionValues()
			} else {
				return carapace.ActionFiles()
			}
		}),
	)
}
