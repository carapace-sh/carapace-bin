package tangled

import (
	"testing"

	jj "github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	jjtemplate "github.com/carapace-sh/carapace-jjlex/pkg/template"
)

// TestCheckVocabulary verifies tangled's template vocabulary is internally
// consistent: all return types resolve within the vocabulary and curated
// self keywords match their methods.
func TestCheckVocabulary(t *testing.T) {
	if errs := jjtemplate.CheckVocabulary(tangledVocabulary); len(errs) > 0 {
		for _, err := range errs {
			t.Error(err)
		}
	}
}

// TestSharedTemplateFunctionsExist verifies that every shared function name
// resolves in jj's TemplateFunctions, guarding against drift when functions
// are renamed upstream.
func TestSharedTemplateFunctionsExist(t *testing.T) {
	for _, name := range append([]string{"false", "true"}, sharedTemplateFunctions...) {
		fn, ok := jj.TemplateFunctions[name]
		if !ok {
			t.Errorf("shared template function %q not found in jj's TemplateFunctions", name)
		} else if fn.Name != name {
			t.Errorf("shared template function %q maps to entry named %q", name, fn.Name)
		}
	}
}
