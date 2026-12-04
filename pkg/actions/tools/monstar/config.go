package monstar

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/style"
)

// ActionConfigKeys completes monstar configuration keys
//
//	app-id (Wayland app-id and desktop-entry hint)
//	background (terminal background color)
func ActionConfigKeys() carapace.Action {
	return carapace.ActionValuesDescribed(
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
	).Tag("config keys").Uid("monstar", "config-key")
}

// ActionConfigValue completes values of a monstar configuration key
// Keys without known values complete no values.
//
//	always (place each spawned child in its own systemd scope)
//	never (keep spawned children in the inherited cgroup)
func ActionConfigValue(key string) carapace.Action {
	if action, ok := configValues[key]; ok {
		return action.UidF(Uid("config-value", "key", key))
	}
	return carapace.ActionValues()
}

var configValues = map[string]carapace.Action{
	"background-blur": carapace.ActionValuesDescribed(
		"always", "request blur even when the background is opaque",
		"false", "never request blur",
		"true", "request blur when the background is translucent",
	).StyleF(style.ForKeyword),
	"background-opacity-cells": carapace.ActionValuesDescribed(
		"false", "keep explicit cell background opacity unaffected",
		"true", "apply background-opacity to cell backgrounds",
	).StyleF(style.ForKeyword),
	"copy-on-select": carapace.ActionValuesDescribed(
		"clipboard", "copy to the primary selection and the clipboard",
		"false", "copy nothing",
		"true", "copy to the primary selection",
	),
	"cursor-color": carapace.ActionValuesDescribed(
		"cell-background", "match the cursor cell's background color",
		"cell-foreground", "match the cursor cell's foreground color",
	),
	"cursor-text": carapace.ActionValuesDescribed(
		"cell-background", "match the cursor cell's background color",
		"cell-foreground", "match the cursor cell's foreground color",
	),
	"font-thicken": carapace.ActionValuesDescribed(
		"false", "draw glyphs as provided by the font",
		"true", "thicken outline glyphs",
	).StyleF(style.ForKeyword),
	"font-thicken-strength": carapace.ActionValuesDescribed(
		"auto", "follow each glyph's text color",
	),
	"inertial-scrolling": carapace.ActionValuesDescribed(
		"false", "stop scrolling when the fingers are lifted",
		"true", "continue scrolling with inertial motion",
	).StyleF(style.ForKeyword),
	"linux-cgroup": carapace.ActionValuesDescribed(
		"always", "place each spawned child in its own systemd scope",
		"never", "keep spawned children in the inherited cgroup",
	),
	"notify-on-command-finish": carapace.ActionValuesDescribed(
		"always", "check focus when the command finishes",
		"never", "do not notify on completed commands",
		"unfocused", "notify when the window is unfocused",
	),
	"notify-on-command-finish-action": carapace.ActionValuesDescribed(
		"bell", "use the compositor's system-bell protocol",
		"no-bell", "disable the bell",
		"no-notify", "disable desktop notifications",
		"notify", "send a desktop notification",
	),
	"presentation": carapace.ActionValuesDescribed(
		"auto", "automatically choose the presentation mode",
		"dmabuf", "share frames with the compositor as dma-buf",
		"shm", "present frames through wl_shm",
	),
	"renderer": carapace.ActionValuesDescribed(
		"cpu", "draw on the CPU",
		"vulkan", "draw on the GPU through a Vulkan swapchain",
	),
	"vulkan-startup": carapace.ActionValuesDescribed(
		"cpu-first", "show CPU frames until Vulkan is ready",
		"wait", "show the first frame only once Vulkan is ready",
	),
}
