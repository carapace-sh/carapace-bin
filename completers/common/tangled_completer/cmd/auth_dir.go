package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_dirCmd = &cobra.Command{
	Use:   "dir",
	Short: "Print the directory where login details are stored",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_dirCmd).Standalone()

	auth_dirCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	auth_dirCmd.Flags().BoolP("version", "V", false, "Print version")
	authCmd.AddCommand(auth_dirCmd)
}
