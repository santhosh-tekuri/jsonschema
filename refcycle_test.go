package jsonschema_test

import (
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

func validateRefCycleSchema(t *testing.T, schema, instance string) error {
	t.Helper()
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(schema))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.AssertContent()
	if err := c.AddResource("https://example.com/schema.json", doc); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("https://example.com/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := jsonschema.UnmarshalJSON(strings.NewReader(instance))
	if err != nil {
		t.Fatal(err)
	}
	return sch.Validate(v)
}

func hasRefCycle(err *jsonschema.ValidationError) bool {
	if _, ok := err.ErrorKind.(*kind.RefCycle); ok {
		return true
	}
	for _, cause := range err.Causes {
		if hasRefCycle(cause) {
			return true
		}
	}
	return false
}

func TestReferenceCyclesAreValidationErrors(t *testing.T) {
	tests := []struct {
		name     string
		schema   string
		instance string
	}{
		{"root", `{"$ref": "#"}`, `{}`},
		{"not", `{"not": {"$ref": "#"}}`, `{}`},
		{"double not", `{"not": {"not": {"$ref": "#"}}}`, `{}`},
		{"if", `{"if": {"$ref": "#"}, "then": false, "else": true}`, `{}`},
		{"anyOf", `{"anyOf": [{"$ref": "#"}, true]}`, `{}`},
		{"oneOf", `{"oneOf": [{"$ref": "#"}, true]}`, `{}`},
		{"indirect", `{"not": {"$ref": "#/$defs/a"}, "$defs": {"a": {"$ref": "#/$defs/b"}, "b": {"$ref": "#/$defs/a"}}}`, `{}`},
		{"property", `{"properties": {"a": {"not": {"$ref": "#/properties/a/not"}}}}`, `{"a": 1}`},
		{"contains", `{"contains": {"$ref": "#/contains"}, "minContains": 0}`, `[1]`},
		{"propertyNames", `{"not": {"propertyNames": {"not": {"$ref": "#/not/propertyNames/not"}}}}`, `{"a": 1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRefCycleSchema(t, tt.schema, tt.instance)
			if err == nil {
				t.Fatal("expected a reference cycle error, got valid")
			}
			verr, ok := err.(*jsonschema.ValidationError)
			if !ok || !hasRefCycle(verr) {
				t.Fatalf("expected a reference cycle error, got %v", err)
			}
		})
	}
}

func TestRecursiveSchemasWithoutCycles(t *testing.T) {
	tests := []struct {
		name     string
		schema   string
		instance string
		valid    bool
	}{
		{
			"recursive tree",
			`{"type": "object", "properties": {"child": {"$ref": "#"}}}`,
			`{"child": {"child": {}}}`,
			true,
		},
		{"not", `{"not": {"type": "string"}}`, `1`, true},
		{"not mismatch", `{"not": {"type": "string"}}`, `"a"`, false},
		{"unevaluated cycle", `{"anyOf": [{"type": "number"}, {"type": "object"}], "if": false, "then": {"$ref": "#"}}`, `1`, true},
		{"conditional", `{"if": {"type": "string"}, "then": false, "else": true}`, `1`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRefCycleSchema(t, tt.schema, tt.instance)
			if got := err == nil; got != tt.valid {
				t.Fatalf("valid = %v, want %v; error: %v", got, tt.valid, err)
			}
		})
	}
}
