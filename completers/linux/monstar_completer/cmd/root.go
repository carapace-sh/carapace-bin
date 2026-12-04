package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/net"
	"github.com/carapace-sh/carapace-bin/pkg/actions/os"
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
				return carapace.ActionValuesDescribed(configKeys...).Suffix("=")
			case 1:
				if values, ok := configValues[c.Parts[0]]; ok {
					return carapace.ActionValues(values...)
				}
				return carapace.ActionValues()
			default:
				return carapace.ActionValues()
			}
		}),
		"rex": carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if strings.HasPrefix(c.Value, "unix://") {
				c.Value = strings.TrimPrefix(c.Value, "unix://")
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

var configKeys = []string{
	"adjust-box-thickness", "adjust box drawing line thickness",
	"adjust-cell-height", "adjust cell height",
	"adjust-cursor-thickness", "adjust cursor line thickness",
	"adjust-overline-thickness", "adjust overline thickness",
	"adjust-strikethrough-thickness", "adjust strikethrough thickness",
	"adjust-underline-thickness", "adjust underline thickness",
	"app-id", "Wayland app-id and desktop-entry hint",
	"background", "terminal background color",
	"background-blur", "request compositor background blur",
	"background-opacity", "opacity of the default terminal background",
	"background-opacity-cells", "apply background-opacity to cell backgrounds",
	"command", "default child command",
	"copy-highlight", "post-copy flash background color",
	"copy-highlight-duration", "post-copy flash duration in milliseconds",
	"copy-highlight-foreground", "post-copy flash text color",
	"copy-on-select", "where a finished selection is copied",
	"cursor-color", "cursor color",
	"cursor-text", "text color beneath a focused block cursor",
	"font-family", "primary font family",
	"font-size", "font size",
	"font-thicken", "thicken outline glyphs",
	"font-thicken-strength", "amount of font thickening",
	"image-storage-limit", "kitty graphics image-data limit per screen",
	"inertial-scrolling", "inertial motion after touchpad scroll release",
	"keybind", "add or replace a key binding",
	"linux-cgroup", "systemd scope for spawned children",
	"mouse-scroll-multiplier", "scrolling multiplier",
	"notify-on-command-finish", "when completed commands can notify",
	"notify-on-command-finish-action", "how the user is notified",
	"notify-on-command-finish-after", "minimum command duration before notifying",
	"palette", "override a palette entry",
	"pipe-command-output", "shell command receiving the last command output",
	"presentation", "how rendered frames reach the compositor",
	"renderer", "rasterizer",
	"scrollback-limit", "terminal page-storage limit",
	"selection-background", "selection background color",
	"selection-foreground", "selected text color",
	"term", "TERM environment variable for the child",
	"theme", "color scheme",
	"vulkan-startup", "how the vulkan renderer starts",
	"window-height", "initial grid height in cells",
	"window-padding-x", "minimum left and right padding",
	"window-padding-y", "minimum top and bottom padding",
	"window-width", "initial grid width in cells",
	"working-directory", "starting directory for the child",
}

var configValues = map[string][]string{
	"background-blur":                 {"always", "false", "true"},
	"background-opacity-cells":        {"false", "true"},
	"copy-on-select":                  {"clipboard", "false", "true"},
	"cursor-color":                    {"cell-background", "cell-foreground"},
	"cursor-text":                     {"cell-background", "cell-foreground"},
	"font-thicken":                    {"false", "true"},
	"font-thicken-strength":           {"auto"},
	"inertial-scrolling":              {"false", "true"},
	"linux-cgroup":                    {"always", "never"},
	"notify-on-command-finish":        {"always", "never", "unfocused"},
	"notify-on-command-finish-action": {"bell", "no-bell", "no-notify", "notify"},
	"presentation":                    {"auto", "dmabuf", "shm"},
	"renderer":                        {"cpu", "vulkan"},
	"vulkan-startup":                  {"cpu-first", "wait"},
}
