package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/net"
	"github.com/carapace-sh/carapace-bin/pkg/actions/os"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/monstar"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "monstar",
	Short: "a small Wayland terminal emulator",
	Long:  "https://github.com/rockorager/monstar",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()
	rootCmd.Flags().SetInterspersed(false)

	rootCmd.Flags().String("app-id", "", "override the app-id configuration value")
	rootCmd.Flags().String("config", "", "load configuration from path")
	rootCmd.Flags().BoolS("e", "e", false, "execute the command directly") // if set positional arguments accept a command
	rootCmd.Flags().String("font", "", "override the font-family configuration value")
	rootCmd.Flags().BoolP("help", "h", false, "print usage information and exit")
	rootCmd.Flags().Bool("hold", false, "keep the window open after the child exits")
	rootCmd.Flags().StringS("o", "o", "", "override a configuration value (key=value)")
	rootCmd.Flags().String("rex", "", "open a new shell on a Rex server")
	rootCmd.Flags().String("rex-block", "", "open a window on a running shell of the server's monstar session")
	rootCmd.Flags().String("title", "", "set the initial window title")
	rootCmd.Flags().Bool("version", false, "print the version identifier and exit")
	rootCmd.Flags().String("window-size-chars", "", "set the initial terminal grid size in cells (columns x rows)")
	rootCmd.Flags().String("window-size-pixels", "", "set the initial window size in physical pixels (width x height)")
	rootCmd.Flags().String("working-directory", "", "directory to start the child in")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"config": carapace.ActionFiles(),
		"font":   os.ActionFontFamilies(),
		"o": carapace.ActionMultiParts("=", func(c carapace.Context) carapace.Action {
			switch len(c.Parts) {
			case 0:
				return monstar.ActionConfigKeys().Suffix("=")
			case 1:
				return monstar.ActionConfigValue(c.Parts[0])
			default:
				return carapace.ActionValues()
			}
		}),
		"rex": carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if rest, ok := strings.CutPrefix(c.Value, "unix://"); ok {
				c.Value = rest
				return carapace.ActionFiles().Invoke(c).Prefix("unix://").ToA()
			}
			return carapace.Batch(
				carapace.ActionValuesDescribed("local", "this machine's server"),
				net.ActionHosts(),
			).ToA()
		}),
		"working-directory": carapace.ActionDirectories(),
	})

	carapace.Gen(rootCmd).PositionalAnyCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if rootCmd.Flag("e").Changed {
				return bridge.ActionCarapaceBin()
			}
			return carapace.ActionValues()
		}),
	)
}
