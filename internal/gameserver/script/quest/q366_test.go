package quest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptfp"
	"github.com/fatal10110/acis_golang/internal/testsupport/scriptpages"
)

// TestQ366MatchesReferenceFingerprints compares the package with the reference
// class: literals, engine calls and hook shapes.
func TestQ366MatchesReferenceFingerprints(t *testing.T) {
	problems, err := scriptfp.Check("q366", []string{"quest.Q366_SilverHairedShaman"},
		// The last row of the reference's drop table is the default case of the Go chance switch,
		// so its id is not written there.
		"count 20988 1:0",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// TestQ366PagesAreInTheDatapack requires every page the quest names to be a
// page of its datapack directory.
func TestQ366PagesAreInTheDatapack(t *testing.T) {
	idx, err := scriptpages.Load()
	if err != nil {
		t.Fatal(err)
	}
	problems, err := scriptpages.CheckPackage(idx, "q366", "quest/Q366_SilverHairedShaman")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
