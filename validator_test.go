package jsonschema_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestValidator(t *testing.T) {
	dirs := map[string]map[string]map[string][]string{
		"./testdata/JSON-Schema-Test-Suite/validation/tests": {
			"format-idn-email.json":    nil,
			"format-idn-hostname.json": nil,
			"format-hostname.json": {
				"validation of A-label (punycode) host names": nil, // punycode validation not implemented
				"validation of host names without IDNA rules": nil, // draft 4, 6 also use IDNA rules
			},
		},
		"./testdata/JSON-Schema-Test-Suite/validation/tests/optional": {
			"zero-terminated-floats.json": nil,
			"ecmascript-regex.json":       nil,
			"format-regex.json":           nil,
		},
		"./testdata/Extra-Test-Suite":          nil,
		"./testdata/Extra-Test-Suite/optional": nil,
	}

	drafts := []struct {
		version int
		draft   *jsonschema.Draft
	}{
		{4, jsonschema.Draft4},
		{6, jsonschema.Draft6},
		{7, jsonschema.Draft7},
		{2019, jsonschema.Draft2019},
		{2020, jsonschema.Draft2020},
	}
	re := regexp.MustCompile(`(\D*)(\d+)`)
	isCompatible := func(compatibility string, version int) bool {
		if len(compatibility) == 0 {
			return true
		}
		valid := true
		for _, constraint := range strings.Split(compatibility, ",") {
			m := re.FindStringSubmatch(constraint)
			op, vstr := m[1], m[2]
			vint, err := strconv.Atoi(vstr)
			if err != nil {
				t.Fatal(err)
			}
			switch op {
			case "":
				valid = version >= vint
			case "<=":
				valid = version <= vint
			case "=":
				valid = version == vint
			}
			if version <= vint {
				break
			}
		}
		return valid
	}

	url := "http://testsuites.com/schema.json"
	for dir, skip := range dirs {
		_ = skip
		ee, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ee {
			if e.IsDir() || path.Ext(e.Name()) != ".json" {
				continue
			}
			skipTestcases, ok := skip[e.Name()]
			if ok && len(skipTestcases) == 0 {
				continue
			}
			fpath := path.Join(dir, e.Name())
			file, err := os.Open(fpath)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				_ = file.Close()
			}()

			var testFile struct {
				Tests []struct {
					Description     string
					Compatibility   string
					Tags            []string
					Schema          any
					ExternalSchemas map[string]any
					Tests           []struct {
						Description string
						Data        any
						Valid       bool
						Errors      []string
					}
				}
			}
			dec := json.NewDecoder(file)
			dec.UseNumber()
			if err := dec.Decode(&testFile); err != nil {
				t.Fatal(err)
			}
			for _, testcase := range testFile.Tests {
				for _, draft := range drafts {
					if !isCompatible(testcase.Compatibility, draft.version) {
						continue
					}
					if slices.Contains(testcase.Tags, "format-annotation") && draft.version < 2019 {
						continue
					}
					skipTests, ok := skipTestcases[testcase.Description]
					if ok && len(skipTests) == 0 {
						continue
					}
					printContext := func() {
						t.Log("FILE:", fpath)
						t.Logf("DRAFT: %d", draft.version)
						t.Logf("TESTCASE: %s", testcase.Description)
					}
					c := jsonschema.NewCompiler()
					c.DefaultDraft(draft.draft)
					if slices.Contains(testcase.Tags, "format-assertion") {
						c.AssertFormat()
					}
					if strings.HasSuffix(dir, "/optional") {
						c.AssertContent()
					}
					if err := c.AddResource(url, testcase.Schema); err != nil {
						printContext()
						t.Fatalf("add resource failed: %v", err)
					}
					for k, v := range testcase.ExternalSchemas {
						if err := c.AddResource(k, v); err != nil {
							printContext()
							t.Fatalf("add resource failed: %v", err)
						}
					}
					sch, err := c.Compile(url)
					if err != nil {
						printContext()
						t.Fatalf("schema compilation failed: %v", err)
					}
					_ = sch

					for _, test := range testcase.Tests {
						err := sch.Validate(test.Data)
						printContext := func() {
							t.Log("FILE:", fpath)
							t.Logf("DRAFT: %d", draft.version)
							t.Logf("TESTCASE: %s", testcase.Description)
							t.Logf("TEST: %s", test.Description)
							gsch, _ := json.Marshal(testcase.Schema)
							t.Log("SCHEMA:", string(gsch))
							data, _ := json.Marshal(test.Data)
							t.Log("DATA:", string(data))
						}
						if got := err == nil; got != test.Valid {
							printContext()
							t.Errorf("VALID: got %v, want %v", got, test.Valid)
							t.Log("")
							if err != nil {
								for _, line := range strings.Split(fmt.Sprintf("%v", err), "\n") {
									t.Logf("%s", line)
								}
								t.Log("")
								for _, line := range strings.Split(fmt.Sprintf("%#v", err), "\n") {
									t.Logf("%s", line)
								}
								t.Log("")
								if verr, ok := err.(*jsonschema.ValidationError); ok {
									detailed, err := json.MarshalIndent(verr.DetailedOutput(), "", "    ")
									if err != nil {
										t.Fatal(err)
									}
									t.Logf("detailed: %s", string(detailed))
									basic, err := json.MarshalIndent(verr.BasicOutput(), "", "    ")
									if err != nil {
										t.Fatal(err)
									}
									t.Logf("basic: %s", string(basic))
								}
							}
							t.FailNow()
						}
						if !test.Valid && len(test.Errors) > 0 {
							got := fmt.Sprintf("%#v", err)
							for _, want := range test.Errors {
								if !strings.Contains(got, want) {
									printContext()
									t.Errorf(" got %s", got)
									t.Errorf("want %s", want)
									t.FailNow()
								}
							}
						}
					}
				}
			}
		}
	}
}

func TestInvalidFloats(t *testing.T) {
	c := jsonschema.NewCompiler()
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"minimum": 0}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AddResource("schema.json", doc); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("schema.json")
	if err != nil {
		t.Fatal(err)
	}

	values := []float64{math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, v := range values {
		err := sch.Validate(v)
		if err == nil {
			t.Errorf("Validate(%v) = nil, want error", v)
		}
	}
}

func TestDepthLimit(t *testing.T) {
	c := jsonschema.NewCompiler()
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"items": { "$ref": "#"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AddResource("schema.json", doc); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("schema.json")
	if err != nil {
		t.Fatal(err)
	}

	v := []any{}
	for i := 0; i < 200000; i++ {
		v = []any{v}
	}
	err = sch.Validate(v)
	if err == nil {
		t.Errorf("Validate(%v) = nil, want error", v)
	}
}

func TestRecursiveAnchorResolvesToResourceRoot(t *testing.T) {
	const resourceSchema = `{
		"$schema": "https://json-schema.org/draft/2019-09/schema",
		"$id": "http://example.com/r",
		"$recursiveAnchor": true,
		"type": "integer",
		"$defs": {
			"entry": {
				"type": "object",
				"properties": {
					"val": { "$recursiveRef": "#" }
				}
			},
			"alias": {
				"$recursiveRef": "#"
			}
		}
	}`

	newCompiler := func(t *testing.T) *jsonschema.Compiler {
		t.Helper()
		c := jsonschema.NewCompiler()
		doc, err := jsonschema.UnmarshalJSON(strings.NewReader(resourceSchema))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.AddResource("http://example.com/r", doc); err != nil {
			t.Fatal(err)
		}
		return c
	}

	t.Run("subschema entry resolves recursiveRef to resource root", func(t *testing.T) {
		c := newCompiler(t)
		sch, err := c.Compile("http://example.com/r#/$defs/entry")
		if err != nil {
			t.Fatal(err)
		}
		if err := sch.Validate(map[string]any{"val": 42}); err != nil {
			t.Errorf("Validate(valid integer val) = %v, want nil", err)
		}
		if err := sch.Validate(map[string]any{"val": map[string]any{}}); err == nil {
			t.Errorf("Validate(object val) = nil, want error")
		}
	})

	t.Run("subschema alias does not trigger false reference cycle", func(t *testing.T) {
		c := newCompiler(t)
		sch, err := c.Compile("http://example.com/r#/$defs/alias")
		if err != nil {
			t.Fatal(err)
		}
		if err := sch.Validate(42); err != nil {
			t.Errorf("Validate(42) = %v, want nil", err)
		}
		if err := sch.Validate("bad"); err == nil {
			t.Errorf("Validate(\"bad\") = nil, want error")
		}
	})

	t.Run("outer schema without recursiveAnchor referencing subschema", func(t *testing.T) {
		c := newCompiler(t)
		outer, err := jsonschema.UnmarshalJSON(strings.NewReader(`{
			"$schema": "https://json-schema.org/draft/2019-09/schema",
			"$id": "http://example.com/outer",
			"$ref": "http://example.com/r#/$defs/entry"
		}`))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.AddResource("http://example.com/outer", outer); err != nil {
			t.Fatal(err)
		}
		sch, err := c.Compile("http://example.com/outer")
		if err != nil {
			t.Fatal(err)
		}
		if err := sch.Validate(map[string]any{"val": 42}); err != nil {
			t.Errorf("Validate(valid integer val) = %v, want nil", err)
		}
		if err := sch.Validate(map[string]any{"val": map[string]any{}}); err == nil {
			t.Errorf("Validate(object val) = nil, want error")
		}
	})

	t.Run("outer schema with recursiveAnchor overrides via its resource root", func(t *testing.T) {
		c := newCompiler(t)
		outer, err := jsonschema.UnmarshalJSON(strings.NewReader(`{
			"$schema": "https://json-schema.org/draft/2019-09/schema",
			"$id": "http://example.com/outer-anchor",
			"$recursiveAnchor": true,
			"type": "string",
			"$defs": {
				"start": {
					"$ref": "http://example.com/r#/$defs/entry"
				}
			}
		}`))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.AddResource("http://example.com/outer-anchor", outer); err != nil {
			t.Fatal(err)
		}
		sch, err := c.Compile("http://example.com/outer-anchor#/$defs/start")
		if err != nil {
			t.Fatal(err)
		}
		if err := sch.Validate(map[string]any{"val": "ok"}); err != nil {
			t.Errorf("Validate(valid string val) = %v, want nil", err)
		}
		if err := sch.Validate(map[string]any{"val": 42}); err == nil {
			t.Errorf("Validate(integer val) = nil, want error")
		}
	})
}
