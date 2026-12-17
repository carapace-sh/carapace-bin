package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var config_templatesCmd = &cobra.Command{
	Use:   "templates",
	Short: "Describe the template types, functions and methods",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(config_templatesCmd).Standalone()

	config_templatesCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	config_templatesCmd.Flags().BoolP("version", "V", false, "Print version")
	configCmd.AddCommand(config_templatesCmd)
}
