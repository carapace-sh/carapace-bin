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
	rootCmd.Flags().BoolS("g", "g", false, "Capture audio using default input during video recording")
	rootCmd.Flags().StringS("G", "G", "", "Capture audio using specified audio source ID during video recording")
	rootCmd.Flags().StringS("B", "B", "", "Open screen capture output in app with bundle id")
	rootCmd.Flags().BoolS("k", "k", false, "Show clicks in video recording mode")
	rootCmd.Flags().BoolS("c", "c", false, "Force screen capture to go to the clipboard")
	rootCmd.Flags().BoolS("p", "p", false, "Use default settings for capture, ignore files argument")
	rootCmd.Flags().StringS("D", "D", "", "Capture from the specified display (1=main, 2=secondary)")
	rootCmd.Flags().BoolS("d", "d", false, "Display errors to the user graphically")
	rootCmd.Flags().StringS("t", "t", "", "Image format: png (default), pdf, jpg, tiff, gif")
	rootCmd.Flags().BoolS("i", "i", false, "Capture screen interactively, by selection or window")
	rootCmd.Flags().BoolS("m", "m", false, "Only capture the main monitor")
	rootCmd.Flags().BoolS("a", "a", false, "Do not capture windows attached to selected window")
	rootCmd.Flags().BoolS("r", "r", false, "Do not add screen dpi meta data to captured file")
	rootCmd.Flags().BoolS("o", "o", false, "In window capture mode, do not capture the shadow of the window")
	rootCmd.Flags().BoolS("x", "x", false, "Do not play sounds")
	rootCmd.Flags().StringS("R", "R", "", "Capture a region of the screen (x,y,width,height)")
	rootCmd.Flags().BoolS("s", "s", false, "Only allow mouse selection mode")
	rootCmd.Flags().StringS("J", "J", "", "Set the starting style of interactive capture (selection, window, video)")
	rootCmd.Flags().BoolS("b", "b", false, "Capture Touch Bar (non-interactive modes only)")
	rootCmd.Flags().BoolS("u", "u", false, "Present UI after screencapture is complete")
	rootCmd.Flags().StringS("V", "V", "", "Capture a video recording for <seconds>")
	rootCmd.Flags().BoolS("v", "v", false, "Capture video recording of the screen")
	rootCmd.Flags().BoolS("w", "w", false, "Only allow window selection mode")
	rootCmd.Flags().StringS("l", "l", "", "Capture a specific window by window id")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"B": carapace.ActionValues(),
		"D": carapace.ActionValues("1", "2", "3"),
		"t": carapace.ActionValues("gif", "jpg", "pdf", "png", "tiff"),
		"J": carapace.ActionValues("selection", "video", "window"),
	})

	carapace.Gen(rootCmd).PositionalAnyCompletion(carapace.ActionFiles())
}
