package completer

import (
	"maps"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
)

type Completers []Completer

func (c Completers) Lookup(variant, group string) (*Completer, bool) {
	sort.Sort(c) // TODO this modifies c
	for _, completer := range c {
		if (variant == "" || completer.Variant == variant) && (group == "" || completer.Group == group) {
			return &completer, true
		}
	}
	return nil, false
}

func (c Completers) Len() int { return len(c) }
func (c Completers) Less(i, j int) bool { // TODO this needs testing (and likely some fixes)
	if cmp := strings.Compare(c[i].Name, c[j].Name); cmp != 0 {
		return cmp < 0
	}

	// choices have highest priority
	if a, b := c[i].Choice, c[j].Choice; a != b {
		return a > b
	}

	// TODO shells? more specific stuff
	groupPriority := map[string]int{
		"user":   -41, // user specs
		"system": -40, // system specs

		// CARAPACE_SHELL: -35 (see below)

		"linux": -10,
		"unix":  -9,

		"darwin":  -8,
		"freebsd": -7,
		"netbsd":  -6,
		"openbsd": -5,
		"bsd":     -4,

		"windows": -3,
		"android": -2,
		"common":  -1,
		// TODO support pseudo os 'termux'?
		"bridge": 1, // lower priority than anything internal

		// other shells than the current one are only relevant
		// for their own builtins - low priority to not shadow
		// actual command completers (current shell is boosted above)
		"bash":       2,
		"bash-ble":   3,
		"cmd":        4,
		"elvish":     5,
		"fish":       6,
		"nushell":    7,
		"oil":        8,
		"powershell": 9,
		"tcsh":       10,
		"xonsh":      11,
		"zsh":        12,
	}

	shell := os.Getenv("CARAPACE_SHELL") // TODO public access of env in carapace
	if shell == "" {
		for _, arg := range os.Args[1:] {
			switch arg {
			case "bash", "bash-ble", "cmd-clink", "elvish", "fish", "nushell", "oil", "powershell", "tcsh", "xonsh", "zsh":
				shell = arg
			}
			if shell != "" {
				break
			}
		}
	}
	switch shell {
	case "bash",
		"bash-ble",
		"elvish",
		"fish",
		"nushell",
		"oil",
		"powershell",
		"tcsh",
		"xonsh",
		"zsh":
		groupPriority[shell] = -35
	case "cmd-clink":
		groupPriority["cmd"] = -35
	}

	// TODO urks - this is getting a bit out of hand. use copy map? needs to still support `force_all` build tag
	switch goos := runtime.GOOS; goos {
	case "android":
		maps.Copy(groupPriority, map[string]int{
			goos:    -15,
			"linux": -14,
			"unix":  -13,
		})
	case "darwin":
		maps.Copy(groupPriority, map[string]int{
			goos:   -15,
			"bsd":  -14,
			"unix": -13,
		})
	case "freebsd", "netbsd", "openbsd":
		maps.Copy(groupPriority, map[string]int{
			goos:   -15,
			"bsd":  -14,
			"unix": -13,
		})
	default:
		groupPriority[goos] = -15 // ensure runime.GOOS has highest priority betwees gooses
	}

	if diff := groupPriority[c[i].Group] - groupPriority[c[j].Group]; diff != 0 {
		return diff < 0 // TODO verify
	}

	if c[i].Group == "bridge" {
		// TODO this should be wrong when the implicit bridge is not configured (default value could have higher priority - or can it?)
		bridges := strings.Split(os.Getenv("CARAPACE_BRIDGES"), ",")
		return slices.Index(bridges, c[i].Variant) < slices.Index(bridges, c[j].Variant)
	}

	return strings.Compare(c[i].Variant, c[j].Variant) < 0
}
func (c Completers) Swap(i, j int) { c[i], c[j] = c[j], c[i] }
