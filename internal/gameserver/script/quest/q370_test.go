package quest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptfp"
	"github.com/fatal10110/acis_golang/internal/testsupport/scriptpages"
)

// TestQ370MatchesReferenceFingerprints compares the package with the reference
// class: literals, engine calls and hook shapes.
func TestQ370MatchesReferenceFingerprints(t *testing.T) {
	problems, err := scriptfp.Check("q370", []string{"quest.Q370_AnElderSowsSeeds"},
		// The last row of the reference's drop table is the default case of the Go chance switch,
		// so its id is not written there.
		"count 20090 1:0",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// TestQ370PagesAreInTheDatapack requires every page the quest names to be a
// page of its datapack directory.
func TestQ370PagesAreInTheDatapack(t *testing.T) {
	idx, err := scriptpages.Load()
	if err != nil {
		t.Fatal(err)
	}
	problems, err := scriptpages.CheckPackage(idx, "q370", "quest/Q370_AnElderSowsSeeds")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
