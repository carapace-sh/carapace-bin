package docker

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

type dockerInvokedValue struct {
	Value   string `json:"value"`
	Display string `json:"display"`
}

func decodeDockerValues(t *testing.T, actual carapace.InvokedAction) []dockerInvokedValue {
	t.Helper()
	b, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Values []dockerInvokedValue `json:"values"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Values
}

func installFakeDocker(t *testing.T, output string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub requires POSIX")
	}
	dir := t.TempDir()
	outFile := filepath.Join(dir, "docker.out")
	if err := os.WriteFile(outFile, []byte(output), 0o600); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "docker")
	content := "#!/bin/sh\ncat " + outFile + "\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestActionRepositoryTagsExactRepoAndRegistryPort(t *testing.T) {
	output := strings.Join([]string{
		"alpine:3.19",
		"alpine-extra:1.0",
		"localhost:5000/app:v1",
		"localhost:5000/app:v2",
		"malformed-no-colon",
		"",
	}, "\n")
	installFakeDocker(t, output)

	t.Run("repositories", func(t *testing.T) {
		got := decodeDockerValues(t, ActionRepositoryTags().Invoke(carapace.Context{Value: ""}))
		want := []dockerInvokedValue{
			{Value: "alpine-extra:", Display: "alpine-extra:"},
			{Value: "alpine:", Display: "alpine:"},
			{Value: "localhost:5000/app:", Display: "localhost:5000/app:"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("repositories = %+v, want %+v", got, want)
		}
	})

	t.Run("exact-repo-tags", func(t *testing.T) {
		got := decodeDockerValues(t, ActionRepositoryTags().Invoke(carapace.Context{Value: "alpine:"}))
		want := []dockerInvokedValue{
			{Value: "alpine:3.19", Display: "3.19"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("alpine tags = %+v, want %+v", got, want)
		}
	})

	t.Run("registry-port-repo-prefix", func(t *testing.T) {
		got := decodeDockerValues(t, ActionRepositoryTags().Invoke(carapace.Context{Value: "localhost:50"}))
		want := []dockerInvokedValue{
			{Value: "localhost:5000/app:", Display: "localhost:5000/app:"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("registry-port repo prefix = %+v, want %+v", got, want)
		}
	})

	t.Run("registry-port-tags", func(t *testing.T) {
		got := decodeDockerValues(t, ActionRepositoryTags().Invoke(carapace.Context{Value: "localhost:5000/app:"}))
		want := []dockerInvokedValue{
			{Value: "localhost:5000/app:v1", Display: "v1"},
			{Value: "localhost:5000/app:v2", Display: "v2"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("registry-port tags = %+v, want %+v", got, want)
		}
	})

	t.Run("malformed-line-no-panic", func(t *testing.T) {
		got := decodeDockerValues(t, ActionRepositoryTags().Invoke(carapace.Context{Value: "malformed-no-colon:"}))
		if len(got) != 0 {
			t.Fatalf("malformed tags = %+v, want empty", got)
		}
	})
}

func TestRepositoryTagsActionCrossPlatform(t *testing.T) {
	output := strings.Join([]string{
		"alpine:3.19",
		"alpine-extra:1.0",
		"localhost:latest",
		"localhost:5000/app:v1",
		"localhost:5000/app:v2",
		"badline",
		":onlytag",
		"onlyrepo:",
		"",
	}, "\n")

	gotTagCandidates := decodeDockerValues(t, repositoryTagsAction(output, carapace.Context{Value: "localhost:5000/app:v"}).Invoke(carapace.Context{Value: "localhost:5000/app:v"}))
	wantTagCandidates := []dockerInvokedValue{
		{Value: "localhost:5000/app:v1", Display: "v1"},
		{Value: "localhost:5000/app:v2", Display: "v2"},
	}
	if !reflect.DeepEqual(gotTagCandidates, wantTagCandidates) {
		t.Fatalf("tag candidates = %+v, want %+v", gotTagCandidates, wantTagCandidates)
	}

	gotLeadingColon := decodeDockerValues(t, repositoryTagsAction(output, carapace.Context{Value: ":v"}).Invoke(carapace.Context{Value: ":v"}))
	if len(gotLeadingColon) != 0 {
		t.Fatalf("leading colon = %+v, want empty", gotLeadingColon)
	}

	gotAmbiguous := decodeDockerValues(t, repositoryTagsAction(output, carapace.Context{Value: "localhost:"}).Invoke(carapace.Context{Value: "localhost:"}))
	wantAmbiguous := []dockerInvokedValue{
		{Value: "localhost:5000/app:", Display: "localhost:5000/app:"},
		{Value: "localhost:latest", Display: "latest"},
	}
	if !reflect.DeepEqual(gotAmbiguous, wantAmbiguous) {
		t.Fatalf("ambiguous localhost: = %+v, want %+v", gotAmbiguous, wantAmbiguous)
	}
}
