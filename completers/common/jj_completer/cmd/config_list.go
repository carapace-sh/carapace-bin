package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var config_listCmd = &cobra.Command{
	Use:     "list [OPTIONS] [NAME]",
	Short:   "List variables set in config files, along with their values",
	Aliases: []string{"l"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(config_listCmd).Standalone()

	config_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	config_listCmd.Flags().Bool("include-defaults", false, "Whether to explicitly include built-in default values in the list")
	config_listCmd.Flags().Bool("include-overridden", false, "Allow printing overridden values")
	config_listCmd.Flags().Bool("repo", false, "Target the repo-level config")
	config_listCmd.Flags().StringP("template", "T", "", "Render each variable using the given template")
	config_listCmd.Flags().Bool("user", false, "Target the user-level config")
	config_listCmd.Flags().Bool("workspace", false, "Target the workspace-level config")
	configCmd.AddCommand(config_listCmd)

	carapace.Gen(config_listCmd).FlagCompletion(carapace.ActionMap{
		"template": jj.ActionConfigListTemplates(),
	})

	carapace.Gen(config_listCmd).PositionalCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			return jj.ActionConfigs(config_listCmd.Flag("include-defaults").Changed).MultiParts(".")
		}),
	)
}
