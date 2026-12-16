package tangled

import (
	"github.com/carapace-sh/carapace"
)

// ActionReactionKinds completes reactions, by emoji or by name
//
//	confused (🫤)
//	heart (❤️)
func ActionReactionKinds() carapace.Action {
	return carapace.ActionValuesDescribed(
		"confused", "🫤",
		"eyes", "👀",
		"heart", "❤️",
		"hooray", "🎉",
		"laugh", "😆",
		"rocket", "🚀",
		"thumbs_down", "👎",
		"thumbs_up", "👍",
		"❤️", "heart",
		"🎉", "hooray",
		"👀", "eyes",
		"👍", "thumbs_up",
		"👎", "thumbs_down",
		"😆", "laugh",
		"🚀", "rocket",
		"🫤", "confused",
	).Tag("reactions").UidF(Uid("reaction-kind"))
}
