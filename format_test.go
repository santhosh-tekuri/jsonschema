package jsonschema_test

import (
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// RFC 6570 section 2.1 defines a literal as
//
//	literals = %x21 / %x23-24 / %x26 / %x28-3B / %x3D / %x3F-5B / %x5D / %x5F /
//	           %x61-7A / %x7E / ucschar / iprivate / pct-encoded
//
// so a double quote, less-than sign, greater-than sign, backslash, caret,
// backtick, vertical bar, space, tab and delete character are not allowed
// outside an expression.
func TestURITemplateLiteralChars(t *testing.T) {
	schema, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"type": "string", "format": "uri-template"}`))
	if err != nil {
		t.Fatal(err)
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource("schema.json", schema); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("schema.json")
	if err != nil {
		t.Fatal(err)
	}

	invalid := []string{`a"b`, "a<b", "a>b", `a\b`, "a^b", "a`b", "a|b", "a b", "a\tb", "a\x7fb"}
	for _, inst := range invalid {
		if err := sch.Validate(inst); err == nil {
			t.Errorf("uri-template %q: got valid, want invalid", inst)
		}
	}

	valid := []string{"a'b", "a%41b", "a\U0001F600b", "a\uE000b", "a\U000F0000b", "dictionary/{term:1}/{term}", ""}
	for _, inst := range valid {
		if err := sch.Validate(inst); err != nil {
			t.Errorf("uri-template %q: got invalid, want valid: %v", inst, err)
		}
	}
}
