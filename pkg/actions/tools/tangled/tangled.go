// Package tangled provides actions for Tangled
package tangled

import (
	"strings"
)

// rkey returns the record key of an AT URI.
func rkey(uri string) string {
	if index := strings.LastIndex(uri, "/"); index != -1 {
		return uri[index+1:]
	}
	return uri
}

// trimmed collapses whitespace and truncates text.
func trimmed(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 60 {
		text = text[:57] + "..."
	}
	return text
}
