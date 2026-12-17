package completer

import (
	"sync"
	"testing"

	"github.com/carapace-sh/carapace-bridge/pkg/choices"
)

func TestCompleterMapFilterDoesNotAliasReceiver(t *testing.T) {
	orig := CompleterMap{
		"git": {{Name: "git", Group: "common"}},
	}

	got := orig.Filter(choices.Choice{})
	got["git"][0].Choice = "mutated"
	got["git"] = append(got["git"], Completer{Name: "git", Group: "overlay"})
	got["extra"] = Completers{{Name: "extra"}}
	delete(got, "git")

	if len(orig) != 1 {
		t.Fatalf("orig map mutated: %+v", orig)
	}
	if _, exists := orig["extra"]; exists {
		t.Fatalf("orig map received extra key: %+v", orig)
	}
	if len(orig["git"]) != 1 || orig["git"][0].Choice != "" {
		t.Fatalf("orig[\"git\"] mutated: %+v", orig["git"])
	}

	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				m := orig.Filter(choices.Choice{})
				m["tmp"] = Completers{{Name: "tmp"}}
				delete(m, "tmp")
			}
		}()
	}
	wg.Wait()
}
