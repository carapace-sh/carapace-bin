package completer

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/carapace-sh/carapace"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	spec "github.com/carapace-sh/carapace-spec"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

func ReadSpecs(dir, group string, parse bool) (CompleterMap, error) {
	var err error
	if dir, err = filepath.Abs(dir); err != nil {
		return nil, err
	}

	r := regexp.MustCompile(`^[^.]+\.yaml$`)
	m := make(CompleterMap)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return m, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		_spec := struct {
			Name        string
			Description string
		}{
			Name: strings.TrimSuffix(entry.Name(), ".yaml"), // TODO reuse completer struct?
		}

		switch {
		case !entry.IsDir() && r.MatchString(entry.Name()):
			if !parse {
				m[_spec.Name] = append(m[_spec.Name], Completer{
					Name:    _spec.Name,
					Group:   group,
					Spec:    filepath.Join(dir, entry.Name()),
					Execute: complete(_spec.Name, spec.ActionSpec(filepath.Join(dir, entry.Name()))),
				})
				continue
			}

			content, err := os.ReadFile(filepath.Join(dir, entry.Name())) // TODO slow - only need to read name/description
			if err != nil {
				return nil, err
			}

			if err := yaml.Unmarshal(content, &_spec); err != nil {
				return nil, err
			}
			_spec.Name, _, _ = strings.Cut(_spec.Name, " ") // cut one-line usage message

			if entry.Name() != _spec.Name+".yaml" {
				return nil, fmt.Errorf("spec filename %#v does not match name %#v", entry.Name(), _spec.Name)
			}

			if !shlex.IsBareWord(_spec.Name, "") {
				carapace.LOG.Printf("skipped invalid completer name %q", _spec.Name)
				continue
			}

			m[_spec.Name] = append(m[_spec.Name], Completer{
				Name:        _spec.Name,
				Description: _spec.Description,
				Group:       group,
				Spec:        filepath.Join(dir, entry.Name()),
				Execute:     complete(_spec.Name, spec.ActionSpec(filepath.Join(dir, entry.Name()))),
			})

		case entry.IsDir():
			variants, err := os.ReadDir(filepath.Join(dir, entry.Name()))
			if err != nil {
				return nil, err
			}

			for _, variant := range variants {
				if variant.IsDir() || !r.MatchString(variant.Name()) {
					continue
				}
				if !parse {
					m[_spec.Name] = append(m[_spec.Name], Completer{
						Name:    _spec.Name,
						Group:   group,
						Spec:    filepath.Join(dir, entry.Name(), variant.Name()),
						Variant: strings.TrimSuffix(variant.Name(), ".yaml"),
						Execute: func() error {
							// TODO load/execute spec
							return nil
						},
					})
					continue
				}

				content, err := os.ReadFile(filepath.Join(dir, entry.Name(), variant.Name())) // TODO slow - only need to read name/description
				if err != nil {
					return nil, err
				}

				variantSpec := struct {
					Name        string
					Description string
				}{
					Name: entry.Name(),
				}
				if err := yaml.Unmarshal(content, &variantSpec); err != nil {
					return nil, err
				}
				variantSpec.Name, _, _ = strings.Cut(variantSpec.Name, " ")

				m[variantSpec.Name] = append(m[variantSpec.Name], Completer{
					Name:        variantSpec.Name,
					Description: variantSpec.Description,
					Group:       group,
					Spec:        filepath.Join(dir, entry.Name(), variant.Name()),
					Variant:     strings.TrimSuffix(variant.Name(), ".yaml"),
					Execute: func() error {
						// TODO load/execute spec
						return nil
					},
				})
			}
		}
	}
	return m, nil
}

// TODO duplicated from cmd/carapace/cmd/completer/
func complete(name string, action carapace.Action) func() error {
	return func() error {
		cmd := &cobra.Command{
			Use:                name,
			DisableFlagParsing: true,
		}
		carapace.Gen(cmd).Standalone()
		carapace.Gen(cmd).PositionalAnyCompletion(
			action,
		)
		return cmd.Execute()
	}
}
