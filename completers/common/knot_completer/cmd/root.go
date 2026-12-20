package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "knot",
	Short: "git server for the Tangled code collaboration platform",
	Long:  "https://tangled.org/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.PersistentFlags().StringP("config", "c", "", "Path to a TOML config file. Environment variables override file values for any `KNOT_*` setting; `/etc/knot/config.toml` is consulted as a final fallback so distro packaging can drop a default in place")
	rootCmd.Flags().BoolP("help", "h", false, "Print help")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"config": carapace.ActionFiles(),
	})
}
