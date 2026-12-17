package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/carapace-sh/carapace-bin/pkg/styles"
	"github.com/carapace-sh/carapace/pkg/style"
	"github.com/spf13/cobra"
)

var issue_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List issues",
	Aliases: []string{"ls"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_listCmd).Standalone()

	issue_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_listCmd.Flags().StringP("limit", "L", "30", "Limit the number of results, up to 1000")
	issue_listCmd.Flags().String("order", "newest", "Show the newest or oldest first")
	issue_listCmd.Flags().StringP("state", "s", "open", "Only show items in this state; closed includes merged pull requests")
	issue_listCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_listCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(issue_listCmd).FlagCompletion(carapace.ActionMap{
		"order": carapace.ActionValues("newest", "oldest"),
		"state": carapace.ActionStyledValues(
			"all", style.Default,
			"closed", styles.Tangled.StateClosed,
			"completed", styles.Tangled.StateCompleted,
			"merged", styles.Tangled.StateMerged,
			"open", styles.Tangled.StateOpen,
		),
	})

	carapace.Gen(issue_listCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionTicketTemplates(),
	})
	issueCmd.AddCommand(issue_listCmd)
}
