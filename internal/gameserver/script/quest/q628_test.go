package quest

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptfp"
	"github.com/fatal10110/acis_golang/internal/testsupport/scriptpages"
)

// TestQ628MatchesReferenceFingerprints compares the package with the reference
// class: literals, engine calls and hook shapes. The 8 is the size the reference
// gives its map of blessings.
func TestQ628MatchesReferenceFingerprints(t *testing.T) {
	problems, err := scriptfp.Check("q628", []string{"quest.Q628_HuntOfTheGoldenRamMercenaryForce"}, "number 8",
		// The reference lists these monsters in its chance table and again in its drop switch,
		// which Go replaces with one comparison.
		"count 21508 2:1", "count 21509 2:1", "count 21510 2:1", "count 21511 2:1", "count 21513 2:1",
		"count 21514 2:1", "count 21515 2:1", "count 21516 2:1", "count 21517 2:1",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// TestQ628PagesAreInTheDatapack requires every page the quest names to be a
// page of its datapack directory.
func TestQ628PagesAreInTheDatapack(t *testing.T) {
	idx, err := scriptpages.Load()
	if err != nil {
		t.Fatal(err)
	}
	problems, err := scriptpages.CheckPackage(idx, "q628", "quest/Q628_HuntOfTheGoldenRamMercenaryForce")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
