package pandoc

import (
	"strings"

	"github.com/carapace-sh/carapace"
)

// ActionInputFormats completes input formats
//
//	markdown
//	latex
func ActionInputFormats() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		if !strings.ContainsAny(c.Value, "+-") {
			return carapace.ActionExecCommand("pandoc", "--list-input-formats")(func(output []byte) carapace.Action {
				lines := strings.Split(string(output), "\n")
				return carapace.ActionValues(lines[:len(lines)-1]...)
			})
		}
		fields := extensionFields(c.Value)
		if len(fields) < 2 || fields[0] == "" {
			return carapace.ActionValues()
		}
		fields = fields[:len(fields)-1] // omit currently completed extension
		return ActionExtensions(fields[0]).Invoke(c).Filter(fields[1:]...).Prefix(strings.Join(fields, "")).ToA()
	}).Tag("input formats")
}

// ActionOutputFormats completes output formats
//
//	pdf
//	html
func ActionOutputFormats() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		if !strings.ContainsAny(c.Value, "+-") {
			return carapace.ActionExecCommand("pandoc", "--list-output-formats")(func(output []byte) carapace.Action {
				lines := strings.Split(string(output), "\n")
				return carapace.ActionValues(lines[:len(lines)-1]...)
			})
		}
		fields := extensionFields(c.Value)
		if len(fields) < 2 || fields[0] == "" {
			return carapace.ActionValues()
		}
		fields = fields[:len(fields)-1] // omit currently completed extension
		return ActionExtensions(fields[0]).Invoke(c).Filter(fields[1:]...).Prefix(strings.Join(fields, "")).ToA()
	}).Tag("output formats")
}

func extensionFields(s string) []string {
	fields := []string{s}
	for {
		last := fields[len(fields)-1]
		if len(last) == 0 {
			break
		}
		offset := 1
		if len(fields) == 1 {
			offset = 0
		}
		if index := strings.IndexAny(last[offset:], "+-"); index > -1 {
			split := offset + index
			fields = append(fields[:len(fields)-1], last[:split], last[split:])
		} else {
			break
		}
	}
	return fields
}

// ActionFormats completes formats
//
//	markdown
//	latex
func ActionFormats() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.Batch(
			ActionInputFormats(),
			ActionOutputFormats(),
		).Invoke(c).Merge().ToA()
	})
}

// ActionExtensions completes extensions
//
//	raw_tex
//	pipe_tables
func ActionExtensions(format string) carapace.Action {
	return carapace.ActionExecCommand("pandoc", "--list-extensions", format)(func(output []byte) carapace.Action {
		lines := strings.Split(string(output), "\n")
		return carapace.ActionValues(lines[:len(lines)-1]...)
	}).Tag("extensions")
}

// ActionHighlightStyles completes highlight styles
//
//	pygments
//	tesla
func ActionHighlightStyles() carapace.Action {
	return carapace.ActionValues(
		"breezeDark",
		"espresso",
		"haddock",
		"kate",
		"monochrome",
		"pygments",
		"tango",
		"zenburn",
	).Tag("highlight styles")
}
