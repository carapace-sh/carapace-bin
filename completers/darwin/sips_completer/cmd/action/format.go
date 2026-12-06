package action

import (
	"strings"

	"github.com/carapace-sh/carapace"
)

func ActionWritableFormats() carapace.Action {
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
