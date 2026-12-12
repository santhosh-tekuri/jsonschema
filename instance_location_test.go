package jsonschema_test

import (
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// collectLocs walks the error tree and returns every instance location,
// encoded with "/" separators so the assertion reads clearly.
func collectLocs(e *jsonschema.ValidationError) []string {
	if e == nil {
		return nil
	}
	out := []string{strings.Join(e.InstanceLocation, "/")}
	for _, c := range e.Causes {
		out = append(out, collectLocs(c)...)
	}
	return out
}

func validate(t *testing.T, schema, instance string) (*jsonschema.ValidationError, error) {
	t.Helper()
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(schema))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := jsonschema.UnmarshalJSON(strings.NewReader(instance))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("mem://s.json", doc); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("mem://s.json")
	if err != nil {
		t.Fatal(err)
	}
	err = sch.Validate(inst)
	if err == nil {
		return nil, nil
	}
	return err.(*jsonschema.ValidationError), err
}

// Sibling branches are where a shared instance-location buffer can go
// wrong: the second sibling must not be allowed to overwrite the token an
// error from the first sibling still refers to.
func TestInstanceLocationSiblings(t *testing.T) {
	tests := []struct {
		name     string
		schema   string
		instance string
		want     []string
	}{
		{
			name:     "flat siblings",
			schema:   `{"type":"array","items":{"type":"integer"}}`,
			instance: `[1,"a",2,"b"]`,
			want:     []string{"1", "3"},
		},
		{
			name:     "nested siblings",
			schema:   `{"type":"array","items":{"type":"array","items":{"type":"integer"}}}`,
			instance: `[["a"],["b"]]`,
			want:     []string{"0/0", "1/0"},
		},
		{
			name:     "object siblings",
			schema:   `{"type":"object","properties":{"x":{"type":"integer"},"y":{"type":"integer"}}}`,
			instance: `{"x":"a","y":"b"}`,
			want:     []string{"x", "y"},
		},
		{
			name:     "deep chain keeps full path",
			schema:   `{"type":"array","items":{"$ref":"#"}}`,
			instance: `[[["x"]]]`,
			want:     nil, // checked below: every location must be a correct prefix
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, err := validate(t, tc.schema, tc.instance)
			if err == nil {
				t.Fatal("expected validation to fail")
			}
			got := collectLocs(e)
			if tc.want == nil {
				// The deepest error must carry the full path and each
				// enclosing cause the matching prefix.
				wantPrefix := []string{"0/0/0", "0/0", "0"}
				for _, w := range wantPrefix {
					found := false
					for _, g := range got {
						if g == w {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("missing location %q in %v", w, got)
					}
				}
				return
			}
			for _, w := range tc.want {
				found := false
				for _, g := range got {
					if g == w {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("missing location %q in %v", w, got)
				}
			}
		})
	}
}
