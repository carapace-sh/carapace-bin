package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "screencapture",
	Short: "capture images from the screen",
	Long:  "https://keith.github.io/xcode-manpages/screencapture.1.html",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().BoolS("C", "C", false, "Capture the cursor as well as the screen")
	rootCmd.Flags().BoolS("M", "M", false, "Screen capture output will go to a new Mail message")
	rootCmd.Flags().BoolS("P", "P", false, "Screen capture output will open in Preview or QuickTime Player")
	rootCmd.Flags().BoolS("S", "S", false, "In window capture mode, capture the screen not the window")
	rootCmd.Flags().StringS("T", "T", "", "Take the picture after a delay of <seconds>, default is 5")
	rootCmd.Flags().BoolS("U", "U", false, "Show interactive toolbar in interactive mode")
	rootCmd.Flags().BoolS("W", "W", false, "Start interaction in window selection mode")
	rootCmd.Flags().BoolS("audio-capture", "g", false, "Capture audio using default input during video recording")
	rootCmd.Flags().StringS("audio-source", "G", "", "Capture audio using specified audio source ID during video recording")
	rootCmd.Flags().StringS("bundleid", "B", "", "Open screen capture output in app with bundle id")
	rootCmd.Flags().BoolS("clicks", "k", false, "Show clicks in video recording mode")
	rootCmd.Flags().BoolS("clipboard", "c", false, "Force screen capture to go to the clipboard")
	rootCmd.Flags().BoolS("defaults", "p", false, "Use default settings for capture, ignore files argument")
	rootCmd.Flags().StringS("display", "D", "", "Capture from the specified display (1=main, 2=secondary)")
	rootCmd.Flags().BoolS("display-errors", "d", false, "Display errors to the user graphically")
	rootCmd.Flags().StringS("format", "t", "", "Image format: png (default), pdf, jpg, tiff, gif")
	rootCmd.Flags().BoolS("interactive", "i", false, "Capture screen interactively, by selection or window")
	rootCmd.Flags().BoolS("m", "m", false, "Only capture the main monitor")
	rootCmd.Flags().BoolS("no-attached", "a", false, "Do not capture windows attached to selected window")
	rootCmd.Flags().BoolS("no-dpi", "r", false, "Do not add screen dpi meta data to captured file")
	rootCmd.Flags().BoolS("no-shadow", "o", false, "In window capture mode, do not capture the shadow of the window")
	rootCmd.Flags().BoolS("no-sound", "x", false, "Do not play sounds")
	rootCmd.Flags().StringS("region", "R", "", "Capture a region of the screen (x,y,width,height)")
	rootCmd.Flags().BoolS("screen", "s", false, "Only allow mouse selection mode")
	rootCmd.Flags().StringS("style", "J", "", "Set the starting style of interactive capture (selection, window, video)")
	rootCmd.Flags().BoolS("touchbar", "b", false, "Capture Touch Bar (non-interactive modes only)")
	rootCmd.Flags().BoolS("ui", "u", false, "Present UI after screencapture is complete")
	rootCmd.Flags().StringS("video", "V", "", "Capture a video recording for <seconds>")
	rootCmd.Flags().BoolS("video-recording", "v", false, "Capture video recording of the screen")
	rootCmd.Flags().BoolS("window", "w", false, "Only allow window selection mode")
	rootCmd.Flags().StringS("windowid", "l", "", "Capture a specific window by window id")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"bundleid": carapace.ActionValues(),
		"display":  carapace.ActionValues("1", "2", "3"),
		"format":   carapace.ActionValues("gif", "jpg", "pdf", "png", "tiff"),
		"style":    carapace.ActionValues("selection", "video", "window"),
	})

	carapace.Gen(rootCmd).PositionalAnyCompletion(carapace.ActionFiles())
}
