package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_config_pathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the path to the user config file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_config_pathCmd).Standalone()

	help_configCmd.AddCommand(help_config_pathCmd)
}
