package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var util_event_listenCmd = &cobra.Command{
	Use:   "listen",
	Short: "Print the repository's live record events as JSON, one per line",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_event_listenCmd).Standalone()

	util_event_listenCmd.Flags().StringSlice("collection", nil, "Filter events by collection: refs, ticket, comment, reaction, artifact or patch (can be repeated or comma-separated)")
	util_event_listenCmd.Flags().String("count", "", "Exit after this many events [default: 1]")
	util_event_listenCmd.Flags().String("cursor", "", "Start from this Jetstream cursor, the time_us of an earlier event")
	util_event_listenCmd.Flags().Bool("follow", false, "Keep listening until interrupted")
	util_event_listenCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	util_event_listenCmd.Flags().String("jetstream", "", "Jetstream to listen to [default: wss://index.tangled.network/subscribe]")
	util_event_listenCmd.Flags().Bool("no-reconnect", false, "Exit when the connection closes instead of reconnecting")
	util_event_listenCmd.Flags().Bool("pretty", false, "Pretty-print each event")
	util_event_listenCmd.Flags().String("ticket", "", "Filter events by issue or pull request: a number like 42, a record key, a Tangled URL or an AT URI")
	util_event_listenCmd.Flags().String("timeout", "", "Exit with status 8 if the events don't arrive within this many seconds")
	util_event_listenCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(util_event_listenCmd).FlagCompletion(carapace.ActionMap{
		"collection": carapace.ActionValues("artifact", "comment", "patch", "reaction", "refs", "ticket").List(","),
		"jetstream":  carapace.ActionValues("wss://index.tangled.network/subscribe"),
	})

	carapace.Gen(util_event_listenCmd).FlagCompletion(carapace.ActionMap{
		"ticket": tangled.ActionTickets(tangled.TicketOpts{}.Default()),
	})
	util_eventCmd.AddCommand(util_event_listenCmd)
}
