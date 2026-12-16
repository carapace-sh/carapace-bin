package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var secret_addCmd = &cobra.Command{
	Use:     "add",
	Short:   "Add a secret",
	Aliases: []string{"create", "new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(secret_addCmd).Standalone()

	secret_addCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	secret_addCmd.Flags().String("value", "", "Value of the secret; other programs on this machine can see command arguments, so prefer stdin")
	secret_addCmd.Flags().BoolP("version", "V", false, "Print version")
	secretCmd.AddCommand(secret_addCmd)
}
