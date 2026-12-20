package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "bobbin",
	Short: "Read-only AppView for Tangled records",
	Long:  "https://tangled.org/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringP("config", "c", "", "Path to a TOML config file. Environment variables override file values for any `BOBBIN_*` setting; `/etc/bobbin/config.toml` is consulted as a final fallback so distro packaging can drop a default in place")
	rootCmd.Flags().BoolP("help", "h", false, "Print help")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"config": carapace.ActionFiles(),
	})
}
