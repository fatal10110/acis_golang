package teleport

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptfp"
	"github.com/fatal10110/acis_golang/internal/testsupport/scriptpages"
)

// TestCastledefendteleporterMatchesReferenceFingerprints compares the package with the reference
// class: literals, engine calls and hook shapes.
func TestCastledefendteleporterMatchesReferenceFingerprints(t *testing.T) {
	problems, err := scriptfp.Check("castledefendteleporter", []string{"script.teleport.CastleDefendTeleporter"},
		// These are coordinates, not NPCs: the reference writes a teleport spot once per
		// gatekeeper offering it, Go once for the gatekeepers sharing it.
		"count 12990 4:1", "count 13035 4:1", "count 13076 4:1", "count 13158 4:1", "count 13288 4:1",
		"count 13417 4:1", "count 13911 4:1", "count 14006 4:1", "count 14071 4:1", "count 16087 4:1",
		"count 16094 4:1", "count 18103 2:1", "count 18123 4:2", "count 22074 2:1", "count 22094 4:2",
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// TestCastledefendteleporterPagesAreInTheDatapack requires every page the teleporter names to be a
// page of its datapack directory.
func TestCastledefendteleporterPagesAreInTheDatapack(t *testing.T) {
	idx, err := scriptpages.Load()
	if err != nil {
		t.Fatal(err)
	}
	problems, err := scriptpages.CheckPackage(idx, "castledefendteleporter", "teleport/CastleDefendTeleporter")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
