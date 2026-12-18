package pandoc

import (
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestExtensionFields(t *testing.T) {
	tests := map[string]string{
		"json+one-two+":      "json|+one|-two|+",
		"":                   "",
		"json":               "json",
		"json-":              "json|-",
		"json--+":            "json|-|-|+",
		"json-one-two+three": "json|-one|-two|+three",
		"-":                  "|-",
		"+foo":               "|+foo",
		"-foo+bar":           "|-foo|+bar",
	}
	for test, expected := range tests {
		t.Run(test, func(t *testing.T) {
			if actual := strings.Join(extensionFields(test), "|"); actual != expected {
				t.Errorf("expected: '%v' actual: '%v'", expected, actual)
			}
		})
	}
}

func TestActionFormatsLeadingSign(t *testing.T) {
	for _, value := range []string{"-", "+", "+smart", "-foo+bar"} {
		t.Run("input/"+value, func(t *testing.T) {
			ActionInputFormats().Invoke(carapace.Context{Value: value})
		})
		t.Run("output/"+value, func(t *testing.T) {
			ActionOutputFormats().Invoke(carapace.Context{Value: value})
		})
	}
}
