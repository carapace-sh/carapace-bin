package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "open",
	Short: "open files and directories",
	Long:  "https://keith.github.io/xcode-manpages/open.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringS("a", "a", "", "Open the file with the specified application")
	rootCmd.Flags().String("arch", "", "Open with the given cpu architecture type and subtype")
	rootCmd.Flags().Bool("args", false, "Pass all remaining arguments to the application")
	rootCmd.Flags().StringS("b", "b", "", "Open the file with the specified bundle identifier")
	rootCmd.Flags().StringArray("env", nil, "Add an environment variable to the launched process (VAR=value)")
	rootCmd.Flags().BoolS("f", "f", false, "Read standard input and open it in TextEdit")
	rootCmd.Flags().BoolP("fresh", "F", false, "Launch the application fresh, without restoring windows")
	rootCmd.Flags().BoolP("header", "h", false, "Search header file locations for headers matching the given filenames")
	rootCmd.Flags().BoolP("background", "g", false, "Do not bring the application to the foreground")
	rootCmd.Flags().BoolP("hide", "j", false, "Launch the app hidden")
	rootCmd.Flags().BoolP("new", "n", false, "Open a new instance of the application even if one is already running")
	rootCmd.Flags().BoolP("reveal", "R", false, "Reveal the file in the Finder instead of opening it")
	rootCmd.Flags().StringS("s", "s", "", "For -h, partial or full SDK name to use")
	rootCmd.Flags().String("stderr", "", "Launch the application with stderr connected to PATH")
	rootCmd.Flags().StringP("stdin", "i", "", "Launch the application with stdin connected to PATH")
	rootCmd.Flags().StringP("stdout", "o", "", "Launch the application with stdout connected to PATH")
	rootCmd.Flags().BoolS("e", "e", false, "Open the file with /Applications/TextEdit.app")
	rootCmd.Flags().BoolS("t", "t", false, "Open the file with the default text editor")
	rootCmd.Flags().StringP("url", "u", "", "Open the specified URL")
	rootCmd.Flags().BoolP("wait-apps", "W", false, "Wait for the opened application to exit")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"a":      carapace.ActionFiles(".app"),
		"b":      carapace.ActionValues(),
		"stdin":  carapace.ActionFiles(),
		"stdout": carapace.ActionFiles(),
		"stderr": carapace.ActionFiles(),
	})

	// After --args the remaining words belong to the application, not open.
	carapace.Gen(rootCmd).PreRun(func(_ *cobra.Command, args []string) {
		for i, arg := range args {
			if arg == "--args" && i < len(args)-1 {
				args[i] = "--"
				break
			}
		}
	})
	carapace.Gen(rootCmd).DashAnyCompletion(carapace.ActionValues())

	carapace.Gen(rootCmd).PositionalAnyCompletion(carapace.ActionFiles())
}
