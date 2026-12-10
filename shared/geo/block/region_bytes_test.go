package block

import "testing"

// TestRegionStoredIsTheParsedSlice pins that a parsed region hands back the
// caller's own bytes, so a consumer can persist or map them without a copy.
func TestRegionStoredIsTheParsedSlice(t *testing.T) {
	b := NewRegionBuilder()
	b.SetFlat(0, 5)
	built := b.Build()
	stored := append([]byte(nil), built.Stored()...)
	parsed, err := ParseRegion(stored)
	if err != nil {
		t.Fatalf("ParseRegion: %v", err)
	}
	got := parsed.Stored()
	if len(got) != parsed.StoredSize() || len(got) != len(stored) || &got[0] != &stored[0] {
		t.Fatalf("Stored() returned %d bytes that are not the parsed slice of %d", len(got), len(stored))
	}
}
