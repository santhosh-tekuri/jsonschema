package jsonschema_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// validateAllocBytes reports how much Validate allocates for an instance of
// the given nesting depth under a recursive schema.
func validateAllocBytes(t *testing.T, depth int) uint64 {
	t.Helper()
	doc, err := jsonschema.UnmarshalJSON(strings.NewReader(`{"type":"array","items":{"$ref":"#"}}`))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := jsonschema.UnmarshalJSON(strings.NewReader(strings.Repeat("[", depth) + "1" + strings.Repeat("]", depth)))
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

	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	e := sch.Validate(inst)
	runtime.ReadMemStats(&m1)
	runtime.KeepAlive(e) // the returned error must stay alive to be counted
	return m1.TotalAlloc - m0.TotalAlloc
}

// A recursive schema produces one error per nesting level, and each error
// keeps its instance location. Cloning a fresh slice per error made that
// O(depth^2): 33 MiB at depth 2000 and 518 MiB at depth 8000 (#302).
// Locations now share one buffer, so allocation grows linearly.
func TestValidateAllocationIsLinear(t *testing.T) {
	const d1, d2 = 1000, 2000
	a1, a2 := validateAllocBytes(t, d1), validateAllocBytes(t, d2)
	ratio := float64(a2) / float64(a1)
	t.Logf("depth %d: %d KiB, depth %d: %d KiB, ratio %.2f (linear 2, quadratic 4)",
		d1, a1>>10, d2, a2>>10, ratio)

	// Linear growth doubles; quadratic quadruples. Anything near 3 means the
	// per-error copy is back.
	if ratio > 3 {
		t.Errorf("allocation grows faster than linearly: ratio %.2f", ratio)
	}
	// Guards the absolute number as well, so a regression is caught even if
	// the ratio happens to look acceptable.
	if a2 > 16<<20 {
		t.Errorf("Validate allocated %d MiB at depth %d, want under 16 MiB", a2>>20, d2)
	}
}
