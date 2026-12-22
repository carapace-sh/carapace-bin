package git

import (
	"github.com/carapace-sh/carapace"
)

// TrailerOwners completes owners of the repository hosts. It is set by
// an init function of the host packages like gh to avoid an import
// cycle.
var TrailerOwners = func() carapace.Action {
	return carapace.ActionValues()
}

// ActionTrailers completes trailer key:value pairs
//
//	Co-authored-by: (author)
//	Signed-off-by: (author)
func ActionTrailers() carapace.Action {
	return carapace.ActionMultiPartsN(":", 2, func(c carapace.Context) carapace.Action {
		switch len(c.Parts) {
		case 0:
			return carapace.ActionValues(
				"Co-authored-by",
				"Helped-by",
				"Signed-off-by",
			).Suffix(":")
		default:
			return carapace.Batch(
				TrailerOwners(), // TODO include email
				ActionAuthors(),
			).ToA()
		}
	}).Tag("trailers")
}
