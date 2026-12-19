package fs

import (
	"bytes"
	"encoding/json"
	"os"
	"runtime"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/style"
)

// ActionMounts completes file system mounts
//
//	/boot/efi (/dev/sda1)
//	/dev (dev)
func ActionMounts() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		switch runtime.GOOS {
		case "darwin":
			return actionMountsDarwin()
		case "windows":
			return actionMountsWindows()
		default:
			return actionMountsProc()
		}
	}).Tag("mounts")
}

func actionMountsProc() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		content, err := os.ReadFile("/proc/mounts")
		if err != nil {
			return carapace.ActionMessage(err.Error())
		}
		return carapace.ActionValuesDescribed(parseMountsProc(string(content))...).StyleF(style.ForPath)
	})
}

func actionMountsDarwin() carapace.Action {
	return carapace.ActionExecCommand("mount")(func(output []byte) carapace.Action {
		return carapace.ActionValuesDescribed(parseMountsDarwin(string(output))...).StyleF(style.ForPath)
	})
}

func actionMountsWindows() carapace.Action {
	return carapace.ActionExecCommand("powershell", "-NoProfile", "-Command", "Get-CimInstance -ClassName Win32_LogicalDisk -Property Caption,ProviderName | Select-Object Caption,ProviderName | ConvertTo-Json -Compress")(func(output []byte) carapace.Action {
		vals, err := parseMountsWindows(output)
		if err != nil {
			return carapace.ActionMessage(err.Error())
		}
		return carapace.ActionValuesDescribed(vals...).StyleF(style.ForPath)
	})
}

func unescapeProcMountPath(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			switch s[i+1 : i+4] {
			case "040":
				b.WriteByte(' ')
				i += 3
				continue
			case "011":
				b.WriteByte('\t')
				i += 3
				continue
			case "012":
				b.WriteByte('\n')
				i += 3
				continue
			case "134":
				b.WriteByte('\\')
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func parseMountsProc(content string) []string {
	vals := make([]string, 0)
	for line := range strings.SplitSeq(content, "\n") {
		if fields := strings.Fields(line); len(fields) > 1 {
			vals = append(vals, unescapeProcMountPath(fields[1]), unescapeProcMountPath(fields[0]))
		}
	}
	return vals
}

func parseMountsDarwin(output string) []string {
	vals := make([]string, 0)
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if beforeMount, after, ok := strings.Cut(line, " on "); ok {
			if idx := strings.LastIndex(after, " ("); idx > 0 {
				vals = append(vals, after[:idx], beforeMount)
			}
		}
	}
	return vals
}

type windowsLogicalDisk struct {
	Caption      string
	ProviderName string
}

func parseMountsWindows(output []byte) ([]string, error) {
	trimmed := bytes.TrimSpace(output)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return []string{}, nil
	}

	var disks []windowsLogicalDisk
	if trimmed[0] == '{' {
		var disk windowsLogicalDisk
		if err := json.Unmarshal(trimmed, &disk); err != nil {
			return nil, err
		}
		disks = []windowsLogicalDisk{disk}
	} else {
		if err := json.Unmarshal(trimmed, &disks); err != nil {
			return nil, err
		}
	}

	vals := make([]string, 0, len(disks)*2)
	for _, d := range disks {
		if d.Caption == "" {
			continue
		}
		vals = append(vals, d.Caption, d.ProviderName)
	}
	return vals, nil
}
