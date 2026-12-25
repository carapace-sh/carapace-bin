package cmd

import (
	"encoding/json"
	"fmt"
	"go/format"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/carapace-sh/carapace"
	spec "github.com/carapace-sh/carapace-spec"
	"github.com/spf13/cobra"
)

var macrosCmd = &cobra.Command{
	Use:   "macros",
	Short: "",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		macros, err := spec.ScanMacros(args...)
		if err != nil {
			return err
		}

		var s string
		switch {
		case cmd.Flag("code").Changed:
			s, err = formatActions(macros)
			if err != nil {
				return err
			}
		default:
			m, err := json.Marshal(macros)
			if err != nil {
				return err
			}
			s = string(m)
		}

		if f := cmd.Flag("output"); f.Changed {
			formatted, err := format.Source([]byte(s))
			if err != nil {
				return err
			}
			if err := os.WriteFile(f.Value.String(), formatted, 0644); err != nil {
				return err
			}
			return nil
		}
		fmt.Println(s)
		return nil
	},
}

// formatActions emits the actions_generated.go content like
// spec.MacroMap.Format("actions"), with import aliases disambiguated
// when the same macro prefix comes from different packages.
func formatActions(macros spec.MacroMap) (string, error) {
	imports := make([]string, 0)
	entries := make([]string, 0)
	aliases := make(map[string]string) // package path -> import alias
	bound := make(map[string]string)   // import alias -> package path

	for _, name := range slices.Sorted(maps.Keys(macros)) {
		macro := macros[name]
		macroPkg, macroFunction, ok := strings.Cut(macro.Function, "#")
		if !ok {
			return "", fmt.Errorf("missing function: %#v", macro)
		}

		var macroType string
		if arg := macro.Args; strings.Contains(arg, ",") {
			entries = append(entries, "// TODO unsupported signature: "+macro.Args)
			continue
		} else if arg == "" {
			macroType = "MacroN"
		} else if strings.Contains(arg, "...") {
			macroType = "MacroV"
		} else {
			macroType = "MacroI"
		}

		alias, ok := aliases[macroPkg]
		if !ok {
			base := varName(macroPrefix(name))
			alias = base
			for i := 2; ; i++ {
				if used, exists := bound[alias]; !exists || used == macroPkg {
					break
				}
				alias = base + "_" + strconv.Itoa(i)
			}
			aliases[macroPkg] = alias
			bound[alias] = macroPkg
			imports = append(imports, fmt.Sprintf("\t%s %q", alias, macroPkg))
		}

		entries = append(entries, fmt.Sprintf(`%q: {
	Name: %q,
	Description: %q,
	Example: %q,
	Function: %q,
	Macro: %s,
},`,
			macro.Name,
			macro.Name,
			macro.Description,
			macro.Example,
			macro.Function,
			fmt.Sprintf("spec.%s(%s.%s).Macro", macroType, alias, macroFunction),
		))
	}

	slices.Sort(imports)
	imports = slices.Compact(imports)

	return fmt.Sprintf(`package actions

import (
%s
	spec "github.com/carapace-sh/carapace-spec"
)

var Macros = spec.MacroMap{%s}
`, strings.Join(imports, "\n"), strings.Join(entries, "\n")), nil
}

// macroPrefix returns the macro name without its last element, which
// doubles as the import alias for the defining package.
func macroPrefix(name string) string {
	if splitted := strings.Split(name, "."); len(splitted) > 1 {
		return strings.Join(splitted[:len(splitted)-1], ".")
	}
	return name
}

func varName(name string) string {
	if name == "go" {
		return "_go"
	}
	if unicode.IsDigit([]rune(name)[0]) {
		name = "_" + name
	}
	return strings.NewReplacer(
		"-", "_",
		".", "_",
	).Replace(name)
}

func init() {
	carapace.Gen(macrosCmd).Standalone()

	macrosCmd.Flags().Bool("code", false, "output code")
	macrosCmd.Flags().String("output", "", "file to write to")
	rootCmd.AddCommand(macrosCmd)
}
