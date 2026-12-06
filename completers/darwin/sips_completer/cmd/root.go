package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "sips",
	Short: "scriptable image processing system",
	Long:  "https://keith.github.io/xcode-manpages/sips.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringP("cropToHeightWidth", "c", "", "Crop to specified height and width")
	rootCmd.Flags().StringP("deleteProperty", "d", "", "Delete the specified property")
	rootCmd.Flags().StringP("getProperty", "g", "", "Get the specified property")
	rootCmd.Flags().BoolP("help", "h", false, "Display usage information")
	rootCmd.Flags().StringP("out", "o", "", "Set output file")
	rootCmd.Flags().StringP("resampleHeight", "Z", "", "Resample to specified height")
	rootCmd.Flags().StringP("resampleHeightWidth", "z", "", "Resample to specified height and width")
	rootCmd.Flags().StringP("rotate", "r", "", "Rotate by specified degrees")
	rootCmd.Flags().StringArrayP("setProperty", "s", nil, "Set the specified property to a value")

	rootCmd.Flag("setProperty").Nargs = 2

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"out": carapace.ActionFiles(),
		"setProperty": carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if len(c.Parts) == 0 {
				return carapace.ActionValues(
					"artist", "cmm", "copyright", "creation", "creator", "description",
					"deviceAttributes0", "deviceAttributes1", "deviceManufacturer", "deviceModel",
					"dpiHeight", "dpiWidth", "format", "formatOptions", "make", "model",
					"platform", "profile", "quality", "renderingIntent", "version",
				)
			}
			switch c.Parts[0] {
			case "format":
				return actionWritableFormats()
			case "formatOptions":
				return carapace.ActionValues("best", "default", "high", "low", "lzw", "normal", "packbits")
			case "quality":
				return carapace.ActionValues("best", "draft", "normal")
			case "renderingIntent":
				return carapace.ActionValues("absolute", "perceptual", "relative", "saturation")
			default:
				return carapace.ActionValues()
			}
		}),
	})

	carapace.Gen(rootCmd).PositionalAnyCompletion(carapace.ActionFiles())
}

func actionWritableFormats() carapace.Action {
	return carapace.ActionExecCommand("sips", "--formats")(func(output []byte) carapace.Action {
		var values []string
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 3 && fields[2] == "Writable" && fields[1] != "--" {
				values = append(values, fields[1], fields[0])
			}
		}
		return carapace.ActionValuesDescribed(values...)
	})
}
