package winget

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/carapace-sh/carapace"
)

var columnRegexp = regexp.MustCompile(`\S+`)

// ActionUpgradablePackages completes packages with an available upgrade
//
//	7zip.7zip (7-Zip 26.02 (x64 edition))
//	Nushell.Nushell (Nushell)
func ActionUpgradablePackages() carapace.Action {
	return carapace.ActionExecCommand("winget", "list", "--accept-source-agreements", "--include-unknown", "--upgrade-available")(func(output []byte) carapace.Action {
		return carapace.ActionValuesDescribed(parsePackages(dropSummary(string(output)))...)
	}).Tag("upgradable packages")
}

// ActionSearchPackages completes packages available from the configured sources
//
//	7zip.7zip (7-Zip)
//	Nushell.Nushell (Nushell)
func ActionSearchPackages() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionExecCommand("winget", "search", "--accept-source-agreements", c.Value)(func(output []byte) carapace.Action {
			return carapace.ActionValuesDescribed(parsePackages(string(output))...)
		})
	}).Tag("packages")
}

func parsePackages(output string) []string {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")

	header := -1
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			header = i
			break
		}
	}
	if header == -1 {
		return []string{}
	}

	starts := make([]int, 0)
	for _, match := range columnRegexp.FindAllStringIndex(lines[header], -1) {
		starts = append(starts, utf8.RuneCountInString(lines[header][:match[0]]))
	}
	if len(starts) < 2 {
		return []string{}
	}

	vals := make([]string, 0)
	for _, line := range lines[header+1:] {
		if strings.TrimSpace(line) == "" || strings.Trim(strings.TrimSpace(line), "- ") == "" {
			continue
		}

		name := column(line, starts, 0)
		id := column(line, starts, 1)
		if id == "" || strings.Contains(id, " ") {
			continue
		}
		vals = append(vals, id, name)
	}
	return vals
}

func dropSummary(output string) string {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return strings.Join(lines[:i], "\n")
		}
	}
	return output
}

func column(line string, starts []int, index int) string {
	runes := []rune(line)
	if index >= len(starts) || starts[index] > len(runes) {
		return ""
	}

	end := len(runes)
	if index+1 < len(starts) && starts[index+1] < end {
		end = starts[index+1]
	}
	return strings.TrimSpace(string(runes[starts[index]:end]))
}
