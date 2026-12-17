package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var reaction_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete a reaction",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reaction_deleteCmd).Standalone()

	reaction_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	reaction_deleteCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	reaction_deleteCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(reaction_deleteCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})

	carapace.Gen(reaction_deleteCmd).PositionalCompletion(
		tangled.ActionReactionKinds(),
	)

	reactionCmd.AddCommand(reaction_deleteCmd)
}
