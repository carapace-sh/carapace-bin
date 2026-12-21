package tangled

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	jj "github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	jjtemplate "github.com/carapace-sh/carapace-jjlex/pkg/template"
	"go.yaml.in/yaml/v3"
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

// loadTemplateManPage reads a tangled scheme man page from the repository.
func loadTemplateManPage(t *testing.T, host string) map[string]string {
	t.Helper()
	path := filepath.Join("..", "..", "..", "..", "man", "tangled", host, host+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing man page %s: %v", path, err)
	}
	page := map[string]string{}
	if err := yaml.Unmarshal(data, page); err != nil {
		t.Fatalf("invalid man page %s: %v", path, err)
	}
	if len(page) == 0 {
		t.Fatalf("empty man page %s", path)
	}
	return page
}

// TestTemplateManPages verifies that the tangled scheme man pages document
// every template method and keyword that completion offers.
func TestTemplateManPages(t *testing.T) {
	for typeName, methods := range tangledTypeMethods {
		if len(methods) == 0 {
			continue
		}
		host := "template-method-" + strings.ToLower(typeName)
		page := loadTemplateManPage(t, host)
		for name := range methods {
			if _, ok := page[name]; !ok {
				t.Errorf("man page %s does not document method %q", host, name)
			}
		}
	}

	for selfType, keywords := range tangledSelfKeywords {
		host := "template-method-" + strings.ToLower(selfType)
		page := loadTemplateManPage(t, host)
		for name := range keywords {
			if _, ok := page[name]; !ok {
				t.Errorf("man page %s does not document keyword %q", host, name)
			}
		}
	}

	if page := loadTemplateManPage(t, "template-keyword"); !slices.Contains(slices.Sorted(maps.Keys(page)), "self") {
		t.Error(`man page template-keyword does not document "self"`)
	}

	functions := loadTemplateManPage(t, "template-function")
	for _, fn := range tangledTemplateFunctions {
		if _, ok := functions[fn.Name]; !ok {
			t.Errorf("man page template-function does not document function %q", fn.Name)
		}
	}
}
