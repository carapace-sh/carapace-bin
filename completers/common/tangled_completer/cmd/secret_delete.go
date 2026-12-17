package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var secret_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete a secret",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(secret_deleteCmd).Standalone()

	secret_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	secret_deleteCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(secret_deleteCmd).PositionalCompletion(
		tangled.ActionSecrets(),
	)
	secretCmd.AddCommand(secret_deleteCmd)
}
