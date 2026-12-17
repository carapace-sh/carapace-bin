package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var util_apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Call an XRPC method on the appview and print the JSON response",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(util_apiCmd).Standalone()

	util_apiCmd.Flags().StringSliceP("field", "f", nil, "Query parameter for GET, or JSON field for POST (can be repeated)")
	util_apiCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	util_apiCmd.Flags().StringP("method", "X", "get", "HTTP method")
	util_apiCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(util_apiCmd).FlagCompletion(carapace.ActionMap{
		"method": carapace.ActionValues("get", "post"),
	})

	carapace.Gen(util_apiCmd).PositionalCompletion(
		carapace.ActionValuesDescribed(
			"com.atproto.identity.resolveHandle", "resolve a handle to a DID",
			"com.atproto.repo.listRecords", "list records of a collection in a repository",
			"org.tangled.actor.searchActorsTypeahead", "find accounts by the beginning of their handle",
			"org.tangled.label.listDefinitions", "list label definitions of a repository",
			"org.tangled.repo.getRepoByName", "fetch a repository by owner DID and name",
			"org.tangled.repo.listArtifacts", "list artifacts of a repository",
			"org.tangled.repo.listCollaborators", "list collaborators of a repository",
			"org.tangled.repo.listForks", "list forks of a repository",
			"org.tangled.repo.listIssues", "list issues of a repository",
			"org.tangled.repo.listPulls", "list pulls of a repository",
			"org.tangled.repo.listRepos", "list repositories of an account",
		),
	)

	utilCmd.AddCommand(util_apiCmd)
}
