package cmd

import (
	"runtime"
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
)

func TestConditions(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace-bin/cmd/carapace")(func(s *sandbox.Sandbox) {
		s.Run("--condition", "").
			Expect(carapace.ActionValuesDescribed(
				"Arch", "checks if the given names contain current `runtime.GOARCH`",
				"Os", "checks if the given names contain current `runtime.GOOS`",
				"Parent", "checks if any parent directory contains one of the given file/directory",
				"Path", "checks if any of the given executables are in PATH",
			).Usage("--condition [condition]"))

		s.Run("--condition", "Os(["+runtime.GOOS+"])", "").
			Expect(carapace.ActionValues("true").
				Usage("--condition [condition]"))

		s.Run("--condition", "Os([nonexistent])", "").
			Expect(carapace.ActionValues("false").
				Usage("--condition [condition]"))

		s.Run("--condition", "Arch(["+runtime.GOARCH+"])", "").
			Expect(carapace.ActionValues("true").
				Usage("--condition [condition]"))

		s.Run("--condition", "Arch([nonexistent])", "").
			Expect(carapace.ActionValues("false").
				Usage("--condition [condition]"))
	})
}
