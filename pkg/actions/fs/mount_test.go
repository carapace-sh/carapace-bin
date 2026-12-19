package fs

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

type mountInvokedValue struct {
	Value       string `json:"value"`
	Description string `json:"description"`
}

func decodeMountValues(t *testing.T, actual carapace.InvokedAction) []mountInvokedValue {
	t.Helper()
	b, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Values []mountInvokedValue `json:"values"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Values
}

func installFakeBinary(t *testing.T, name, output string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub requires POSIX")
	}
	dir := t.TempDir()
	outFile := filepath.Join(dir, name+".out")
	if err := os.WriteFile(outFile, []byte(output), 0o600); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, name)
	content := "#!/bin/sh\ncat " + outFile + "\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestActionMountsDarwinParenthesesInPath(t *testing.T) {
	output := strings.Join([]string{
		"/dev/disk3s1 on / (apfs, sealed, local, read-only, journaled)",
		"/dev/disk4s1 on /Volumes/Backup (2025) (apfs, local, nodev, nosuid, journaled)",
		"",
	}, "\n")
	installFakeBinary(t, "mount", output)

	got := decodeMountValues(t, actionMountsDarwin().Invoke(carapace.Context{}))
	want := []mountInvokedValue{
		{Value: "/", Description: "/dev/disk3s1"},
		{Value: "/Volumes/Backup (2025)", Description: "/dev/disk4s1"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("actionMountsDarwin() = %+v, want %+v", got, want)
	}
}

func TestActionMountsWindowsSingleObjectAndArray(t *testing.T) {
	t.Run("single-object", func(t *testing.T) {
		installFakeBinary(t, "powershell", `{"Caption":"C:","ProviderName":null}`)
		got := decodeMountValues(t, actionMountsWindows().Invoke(carapace.Context{}))
		want := []mountInvokedValue{
			{Value: "C:", Description: ""},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("single-object actionMountsWindows() = %+v, want %+v", got, want)
		}
	})

	t.Run("array", func(t *testing.T) {
		installFakeBinary(t, "powershell", `[{"Caption":"C:","ProviderName":null},{"Caption":"Z:","ProviderName":"\\\\server\\share"}]`)
		got := decodeMountValues(t, actionMountsWindows().Invoke(carapace.Context{}))
		want := []mountInvokedValue{
			{Value: "C:", Description: ""},
			{Value: "Z:", Description: `\\server\share`},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("array actionMountsWindows() = %+v, want %+v", got, want)
		}
	})

	t.Run("empty", func(t *testing.T) {
		installFakeBinary(t, "powershell", "")
		actual := actionMountsWindows().Invoke(carapace.Context{})
		b, err := json.Marshal(actual)
		if err != nil {
			t.Fatal(err)
		}
		var payload struct {
			Values   []mountInvokedValue `json:"values"`
			Messages []string            `json:"messages"`
		}
		if err := json.Unmarshal(b, &payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.Values) != 0 || len(payload.Messages) != 0 {
			t.Fatalf("empty actionMountsWindows() = values:%+v messages:%+v, want empty without error", payload.Values, payload.Messages)
		}
	})
}

func TestParseMountsProcEscapes(t *testing.T) {
	content := strings.Join([]string{
		`//server/my\040share /mnt/a\040b\011c\134040\012d cifs rw 0 0`,
		`/dev/sda1 /boot/efi vfat rw 0 0`,
		``,
	}, "\n")

	got := parseMountsProc(content)
	want := []string{
		"/mnt/a b\tc\\040\nd", "//server/my share",
		"/boot/efi", "/dev/sda1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseMountsProc() = %#v, want %#v", got, want)
	}
}

func TestParseMountsDarwinCrossPlatform(t *testing.T) {
	output := "/dev/disk4s1 on /Volumes/Backup (2025) (apfs, local)\r\n"
	got := parseMountsDarwin(output)
	want := []string{"/Volumes/Backup (2025)", "/dev/disk4s1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseMountsDarwin() = %#v, want %#v", got, want)
	}
}

func TestParseMountsWindowsCrossPlatform(t *testing.T) {
	got, err := parseMountsWindows([]byte(`{"Caption":"C:","ProviderName":null}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"C:", ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseMountsWindows(single) = %#v, want %#v", got, want)
	}

	gotNull, err := parseMountsWindows([]byte("null\n"))
	if err != nil {
		t.Fatalf("unexpected error for null: %v", err)
	}
	if len(gotNull) != 0 {
		t.Fatalf("parseMountsWindows(null) = %#v, want empty", gotNull)
	}
}
