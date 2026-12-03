# carapace-parse

`carapace-parse` reads GNU-style command help from standard input and writes a
Go source file with a Cobra command and flag definitions for a Carapace
completer.

## Install

With the Go version required by `go.mod`, run the installation from a checkout
of this repository so Go uses the repository's dependency replacements.

```sh
git clone https://github.com/carapace-sh/carapace-bin.git
cd carapace-bin
go install ./cmd/carapace-parse
```

Make sure your Go binary directory (`$GOBIN`, or `$(go env GOPATH)/bin` when
`GOBIN` is unset) is on your `PATH`.

## Generate a completer

On a system with GNU Coreutils, use the help output of `ln` to generate a
starting point for its completer.

```sh
ln --help | carapace-parse --name ln --short 'Create links' > root.go
```

Use `--parent` when generating a subcommand, with `root` for a direct child of
the top-level command. Review the generated flags and add argument completions
by hand. The parser reads the help's flag descriptions and does not infer what
values the command accepts.
