package kv

import "testing"

func TestTrimValues(t *testing.T) {
	// Test nil map returns empty non-nil map
	var nilMap map[string]string
	got := TrimValues(nilMap)
	if got == nil {
		t.Fatalf("TrimValues(nil) returned nil, want empty map")
	}
	if len(got) != 0 {
		t.Fatalf("TrimValues(nil) returned map with %d elements, want 0", len(got))
	}

	// Test value with surrounding spaces and tabs
	m1 := map[string]string{
		"a": "  value  ",
		"b": "\tvalue\t",
		"c": " \t value \t ",
		"d": "nowhitespace",
	}
	got = TrimValues(m1)
	want := map[string]string{
		"a": "value",
		"b": "value",
		"c": "value",
		"d": "nowhitespace",
	}
	if len(got) != len(want) {
		t.Fatalf("TrimValues length mismatch: got %d, want %d", len(got), len(want))
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("TrimValues[%q] = %q, want %q", k, got[k], v)
		}
	}

	// Test that input stays unchanged
	original := map[string]string{
		"x": "  spaced  ",
		"y": "\ttabbed\t",
	}
	// Make a copy to verify original values
	originalCopy := make(map[string]string)
	for k, v := range original {
		originalCopy[k] = v
	}
	
	_ = TrimValues(original)
	
	// Verify original map wasn't modified
	if len(original) != len(originalCopy) {
		t.Fatalf("TrimValues modified input map length: got %d, want %d", len(original), len(originalCopy))
	}
	for k, v := range originalCopy {
		if original[k] != v {
			t.Fatalf("TrimValues modified input map[%q]: got %q, want %q", k, original[k], v)
		}
	}
}
