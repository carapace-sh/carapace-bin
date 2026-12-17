package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var config_getCmd = &cobra.Command{
	Use:   "get",
	Short: "Print the value of a config option",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(config_getCmd).Standalone()

	config_getCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	config_getCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(config_getCmd).PositionalCompletion(
		tangled.ActionConfigKeys(),
	)
	configCmd.AddCommand(config_getCmd)
}
