package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_config_templatesCmd = &cobra.Command{
	Use:   "templates",
	Short: "Describe the template types, functions and methods",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_config_templatesCmd).Standalone()

	help_configCmd.AddCommand(help_config_templatesCmd)
}
