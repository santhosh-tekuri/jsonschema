package jsonschema_test

import (
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// rfc 3987 builds ipath and ifragment from ipchar, which has no private-use
// characters, and allows iprivate only in the query. A private-use character
// may therefore appear literally in the query, and percent-encoded anywhere.
func TestIRIPrivateUse(t *testing.T) {
	const (
		bmp = string(rune(0xE000))  // private use, basic multilingual plane
		sp  = string(rune(0xF0000)) // private use, supplementary plane
	)
	tests := []struct {
		format string
		value  string
		valid  bool
	}{
		{"iri", "http://example.com/?q=" + sp, true},
		{"iri", "http://example.com/?q=" + bmp, true},
		{"iri", "http://example.com/?q=" + sp + "#frag", true},
		{"iri", "http://example.com/?q=%EF%80%80", true},
		{"iri", "http://example.com/#q=" + sp, false},
		{"iri", "http://example.com/#q=" + bmp, false},
		{"iri", "http://example.com/#q=%EF%80%80", true},
		{"iri", "http://example.com/" + sp, false},
		{"iri", "http://example.com/" + bmp + "/x", false},
		{"iri", "http://" + bmp + ".example.com/", false},
		{"iri", bmp + "@example.com", false},
		{"iri-reference", "?q=" + sp, true},
		{"iri-reference", "#q=" + sp, false},
		{"iri-reference", "/" + sp, false},
		{"iri-reference", "#q=%EF%80%80", true},
		{"iri-reference", sp + "@example.com", false},
	}
	for _, tt := range tests {
		c := jsonschema.NewCompiler()
		c.DefaultDraft(jsonschema.Draft7)
		if err := c.AddResource("schema.json", map[string]any{"format": tt.format}); err != nil {
			t.Fatal(err)
		}
		sch, err := c.Compile("schema.json")
		if err != nil {
			t.Fatal(err)
		}
		if got := sch.Validate(tt.value) == nil; got != tt.valid {
			t.Errorf("%s %q: valid got %v, want %v", tt.format, tt.value, got, tt.valid)
		}
	}
}
