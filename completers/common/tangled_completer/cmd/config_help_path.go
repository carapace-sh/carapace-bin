package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var config_help_pathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the path to the user config file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(config_help_pathCmd).Standalone()

	config_helpCmd.AddCommand(config_help_pathCmd)
}
