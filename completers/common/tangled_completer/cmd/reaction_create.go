package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var reaction_createCmd = &cobra.Command{
	Use:     "create",
	Short:   "React to an issue, pull request or comment",
	Aliases: []string{"new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(reaction_createCmd).Standalone()

	reaction_createCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	reaction_createCmd.Flags().String("on", "", "Issue or pull request to react to: a number like 42, a record key, a Tangled URL or an AT URI")
	reaction_createCmd.Flags().String("on-comment", "", "Comment to react to: a record key, an AT URI, or a Tangled URL ending in #comment-RKEY")
	reaction_createCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	reaction_createCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(reaction_createCmd).PositionalCompletion(
		tangled.ActionReactionKinds(),
	)

	carapace.Gen(reaction_createCmd).FlagCompletion(carapace.ActionMap{
		"on": tangled.ActionTickets(tangled.TicketOpts{}.Default()),
	})

	carapace.Gen(reaction_createCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	reactionCmd.AddCommand(reaction_createCmd)
}
