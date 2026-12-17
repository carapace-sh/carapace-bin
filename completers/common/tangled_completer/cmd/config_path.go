package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var config_pathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the path to the user config file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(config_pathCmd).Standalone()

	config_pathCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	config_pathCmd.Flags().BoolP("version", "V", false, "Print version")
	configCmd.AddCommand(config_pathCmd)
}
