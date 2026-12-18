package number

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/carapace-sh/carapace"
	"golang.org/x/mod/semver"
)

// ActionSemanticVersions completes the next semantic version based on the given existing versions.
//
//	v0.20.4 (next patch version)
//	v0.21.0 (next minor version)
func ActionSemanticVersions(versions ...string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		input := versions
		if len(input) == 0 {
			input = []string{"v0.0.0"}
		}

		normalized := make([]string, len(input))
		withoutPrefix := make(map[string]bool)
		for index, version := range input {
			switch {
			case semver.IsValid(version):
				// valid
				normalized[index] = version
			case semver.IsValid("v" + version):
				// support versions without 'v' prefix as well
				v := "v" + version
				withoutPrefix[semver.Canonical(v)] = true
				normalized[index] = v
			default:
				// skip invalid
				normalized[index] = ""
			}
		}

		sort.Sort(semver.ByVersion(normalized))
		canonical := semver.Canonical(normalized[len(normalized)-1])
		if canonical == "" {
			return carapace.ActionMessage("invalid version %#v", input[0])
		}

		prefix := "v"
		if withoutPrefix[canonical] {
			prefix = ""
		}

		r := regexp.MustCompile(`^v(?P<major>[0-9]+)\.(?P<minor>[0-9]+)\.(?P<patch>[0-9]+)`)
		vals := make([]string, 0)
		if matches := r.FindStringSubmatch(canonical); matches != nil {
			// valid format ensured by semver.Canonical
			major, _ := strconv.Atoi(matches[1])
			minor, _ := strconv.Atoi(matches[2])
			patch, _ := strconv.Atoi(matches[3])

			if prerelease := semver.Prerelease(canonical); prerelease != "" {
				vals = append(vals,
					fmt.Sprintf("%v%v.%v.%v%v", prefix, major, minor, patch, nextPrerelease(prerelease)), "next prerelease version",
					fmt.Sprintf("%v%v.%v.%v", prefix, major, minor, patch), "next version",
					fmt.Sprintf("%v%v.%v.%v", prefix, major+1, 0, 0), "next major version",
					fmt.Sprintf("%v%v.%v.%v", prefix, major, minor+1, 0), "next minor version",
					fmt.Sprintf("%v%v.%v.%v", prefix, major, minor, patch+1), "next patch version",
				)
			} else {
				vals = append(vals,
					fmt.Sprintf("%v%v.%v.%v", prefix, major+1, 0, 0), "next major version",
					fmt.Sprintf("%v%v.%v.%v", prefix, major, minor+1, 0), "next minor version",
					fmt.Sprintf("%v%v.%v.%v", prefix, major, minor, patch+1), "next patch version",
				)
			}
		}
		return carapace.ActionValuesDescribed(vals...)
	})
}

// nextPrerelease increments the trailing numeric identifier of a prerelease suffix.
func nextPrerelease(prerelease string) string {
	prerelease = strings.TrimPrefix(prerelease, "-")
	if prerelease == "" {
		return ""
	}
	// Increment a trailing numeric run (e.g. "rc1" -> "rc2", "tabdance.1" -> "tabdance.2").
	if loc := regexp.MustCompile(`[0-9]+$`).FindStringIndex(prerelease); loc != nil {
		prefix := prerelease[:loc[0]]
		value, _ := strconv.Atoi(prerelease[loc[0]:])
		return "-" + prefix + strconv.Itoa(value+1)
	}
	return "-" + prerelease + ".1"
}
