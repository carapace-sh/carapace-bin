package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var config_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List config options as NAME = VALUE",
	Aliases: []string{"ls"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(config_listCmd).Standalone()

	config_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	config_listCmd.Flags().Bool("include-defaults", false, "Include the built-in defaults")
	config_listCmd.Flags().Bool("show-origin", false, "Show where each option was set")
	config_listCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(config_listCmd).PositionalCompletion(
		tangled.ActionConfigKeys(),
	)
	configCmd.AddCommand(config_listCmd)
}
