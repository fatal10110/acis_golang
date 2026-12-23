package quest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptfp"
	"github.com/fatal10110/acis_golang/internal/testsupport/scriptpages"
)

// TestQ023MatchesReferenceFingerprints compares the package with the reference
// class: literals, engine calls and hook shapes.
func TestQ023MatchesReferenceFingerprints(t *testing.T) {
	problems, err := scriptfp.Check("q023", []string{"quest.Q023_LidiasHeart"},
		// The reference writes the ghost's id as a constant and again as a number where it spawns
		// it; Go names it once.
		"count 31524 2:1",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// TestQ023PagesAreInTheDatapack requires every page the quest names to be a
// page of its datapack directory.
func TestQ023PagesAreInTheDatapack(t *testing.T) {
	idx, err := scriptpages.Load()
	if err != nil {
		t.Fatal(err)
	}
	problems, err := scriptpages.CheckPackage(idx, "q023", "quest/Q023_LidiasHeart")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
