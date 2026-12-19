package net

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/style"
)

type invokedValue struct {
	Value       string `json:"value"`
	Description string `json:"description"`
	Style       string `json:"style"`
}

func decodeInvokedValues(t *testing.T, actual carapace.InvokedAction) []invokedValue {
	t.Helper()
	b, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Values []invokedValue `json:"values"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Values
}

func installFakeNmcli(t *testing.T, output string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stub requires POSIX")
	}
	dir := t.TempDir()
	outFile := filepath.Join(dir, "nmcli.out")
	if err := os.WriteFile(outFile, []byte(output), 0o600); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "nmcli")
	content := "#!/bin/sh\ncat " + outFile + "\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestActionConnections(t *testing.T) {
	output := strings.Join([]string{
		`Home\:5G:1111-2222:802-11-wireless:wlan0`,
		`Corp\\VPN:3333-4444:vpn:tun0`,
		`malformed-line`,
		``,
	}, "\n")
	installFakeNmcli(t, output)

	got := decodeInvokedValues(t, ActionConnections().Invoke(carapace.Context{}))
	want := []invokedValue{
		{Value: "Corp\\VPN", Description: "vpn 3333-4444"},
		{Value: "Home:5G", Description: "802-11-wireless 1111-2222"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ActionConnections() = %+v, want %+v", got, want)
	}
}

func TestActionBssids(t *testing.T) {
	output := strings.Join([]string{
		`AA\:BB\:CC\:DD\:EE\:FF:Cafe\:5G:▂▄▆█`,
		`11\:22\:33\:44\:55\:66:Corp\\Guest:▂▄__`,
		`99\:88\:77\:66\:55\:44::▂___`,
		`short`,
		``,
	}, "\n")
	installFakeNmcli(t, output)

	got := decodeInvokedValues(t, ActionBssids().Invoke(carapace.Context{}))
	want := []invokedValue{
		{Value: "11:22:33:44:55:66", Description: `Corp\Guest`, Style: style.Magenta},
		{Value: "AA:BB:CC:DD:EE:FF", Description: "Cafe:5G", Style: style.Green},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ActionBssids() = %+v, want %+v", got, want)
	}
}

func TestActionSsids(t *testing.T) {
	output := strings.Join([]string{
		`AA\:BB\:CC\:DD\:EE\:FF:Cafe\:5G:▂▄▆█`,
		`11\:22\:33\:44\:55\:66:Corp\\Guest:▂▄__`,
		`99\:88\:77\:66\:55\:44::▂___`,
		`short`,
		``,
	}, "\n")
	installFakeNmcli(t, output)

	got := decodeInvokedValues(t, ActionSsids().Invoke(carapace.Context{}))
	want := []invokedValue{
		{Value: "Cafe:5G", Description: "AA:BB:CC:DD:EE:FF", Style: style.Green},
		{Value: `Corp\Guest`, Description: "11:22:33:44:55:66", Style: style.Magenta},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ActionSsids() = %+v, want %+v", got, want)
	}
}

func TestSplitNmcliTerse(t *testing.T) {
	tests := []struct {
		name string
		line string
		want []string
	}{
		{
			name: "escaped-colons-and-backslashes",
			line: `AA\:BB\:CC\:DD\:EE\:FF:Cafe\:5G\\Lab:▂▄▆█`,
			want: []string{"AA:BB:CC:DD:EE:FF", `Cafe:5G\Lab`, "▂▄▆█"},
		},
		{
			name: "empty-middle-field",
			line: `AA\:BB::▂___`,
			want: []string{"AA:BB", "", "▂___"},
		},
		{
			name: "trailing-backslash",
			line: `foo:bar\`,
			want: []string{"foo", `bar\`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := splitNmcliTerse(tc.line); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("splitNmcliTerse(%q) = %#v, want %#v", tc.line, got, tc.want)
			}
		})
	}
}

func TestParseNmcliTerseEdgeCases(t *testing.T) {
	if got := parseConnections(""); len(got) != 0 {
		t.Fatalf("parseConnections(\"\") = %#v, want empty", got)
	}
	if got := parseConnections("Home\\:5G:uuid-1:wifi"); !reflect.DeepEqual(got, []string{"Home:5G", "wifi uuid-1"}) {
		t.Fatalf("parseConnections without trailing newline = %#v", got)
	}
	if got := parseWifiNetworks("", false); len(got) != 0 {
		t.Fatalf("parseWifiNetworks(\"\") = %#v, want empty", got)
	}
	if got := parseWifiNetworks("short\nAA\\:BB:only-two\n", true); len(got) != 0 {
		t.Fatalf("parseWifiNetworks malformed = %#v, want empty", got)
	}
}
