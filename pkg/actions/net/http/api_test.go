package http

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestActionOpenApiPathsPathItemFields(t *testing.T) {
	specs := map[string]string{
		"yaml": `
openapi: 3.0.0
paths:
  /pets/{petId}:
    summary: a pet
    description: operations on a pet
    parameters:
      - name: petId
        in: path
        required: true
    get:
      summary: Info for a specific pet
  /users:
    get:
      summary: List users
`,
		"json": `{
  "openapi": "3.0.0",
  "paths": {
    "/pets/{petId}": {
      "summary": "a pet",
      "description": "operations on a pet",
      "parameters": [{"name": "petId", "in": "path", "required": true}],
      "get": {"summary": "Info for a specific pet"}
    },
    "/users": {
      "get": {"summary": "List users"}
    }
  }
}`,
	}

	for name, spec := range specs {
		t.Run(name, func(t *testing.T) {
			actual := ActionOpenApiPaths(OpenApiPathOpts{Spec: spec}).Invoke(carapace.Context{})
			b, err := json.Marshal(actual)
			if err != nil {
				t.Fatal(err)
			}
			s := string(b)
			for _, value := range []string{"/pets/{petId}", "/users"} {
				if !strings.Contains(s, `"`+value+`"`) {
					t.Errorf("expected value %q in %s", value, s)
				}
			}
			if !strings.Contains(s, `"Info for a specific pet"`) {
				t.Errorf("expected operation summary in %s", s)
			}
		})
	}
}
