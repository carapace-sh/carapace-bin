package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var configTemplateCmd = &cobra.Command{
	Use:   "config-template",
	Short: "Print a fully-commented TOML template to stdout. Use this to seed `config.toml` for a fresh deploy",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(configTemplateCmd).Standalone()

	configTemplateCmd.Flags().BoolP("help", "h", false, "Print help")
	rootCmd.AddCommand(configTemplateCmd)
}
