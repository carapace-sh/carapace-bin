package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var config_help_templatesCmd = &cobra.Command{
	Use:   "templates",
	Short: "Describe the template types, functions and methods",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(config_help_templatesCmd).Standalone()

	config_helpCmd.AddCommand(config_help_templatesCmd)
}
