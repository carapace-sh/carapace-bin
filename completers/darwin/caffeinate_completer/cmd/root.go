package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/ps"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "caffeinate",
	Short: "prevent the system from sleeping",
	Long:  "https://keith.github.io/xcode-manpages/caffeinate.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().BoolS("display", "d", false, "Create an assertion to prevent the display from sleeping")
	rootCmd.Flags().StringS("pid", "w", "", "Wait for the process with the specified pid to exit")
	rootCmd.Flags().BoolS("prevent-disk", "m", false, "Create an assertion to prevent the disk from idle sleeping")
	rootCmd.Flags().BoolS("prevent-idle", "i", false, "Create an assertion to prevent the system from idle sleeping")
	rootCmd.Flags().BoolS("prevent-sleep", "s", false, "Create an assertion to prevent the system from sleeping")
	rootCmd.Flags().BoolS("prevent-user", "u", false, "Create an assertion to declare that user is active")
	rootCmd.Flags().StringS("timeout", "t", "", "Specifies the timeout value in seconds")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"pid": ps.ActionProcessIds(),
	})

	carapace.Gen(rootCmd).PositionalAnyCompletion(
		carapace.ActionFiles(),
	)
}
