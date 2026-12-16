package action

import (
	"github.com/carapace-sh/carapace"
)

func ActionProcessNames() carapace.Action {
	return carapace.ActionValues(
		"ladybird", "ladybird-audio", "ladybird-camera", "ladybird-gpu", "ladybird-hub",
		"ladybird-image", "ladybird-media", "ladybird-net", "ladybird-render", "ladybird-video", "ladybird-webrtc",
	)
}
