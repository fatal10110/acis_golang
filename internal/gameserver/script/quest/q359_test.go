package quest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptfp"
	"github.com/fatal10110/acis_golang/internal/testsupport/scriptpages"
)

// TestQ359MatchesReferenceFingerprints compares the package with the reference
// class: literals, engine calls and hook shapes.
func TestQ359MatchesReferenceFingerprints(t *testing.T) {
	problems, err := scriptfp.Check("q359", []string{"quest.Q359_ForSleeplessDeadmen"},
		// The last row of the reference's drop table is the default case of the Go chance switch,
		// so its id is not written there.
		"count 21008 1:0",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// TestQ359PagesAreInTheDatapack requires every page the quest names to be a
// page of its datapack directory.
func TestQ359PagesAreInTheDatapack(t *testing.T) {
	idx, err := scriptpages.Load()
	if err != nil {
		t.Fatal(err)
	}
	problems, err := scriptpages.CheckPackage(idx, "q359", "quest/Q359_ForSleeplessDeadmen")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
