package tutorial

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptfp"
)

// TestMatchesReferenceFingerprints compares the family package with the union
// of its reference classes: literals, engine calls and hook shapes. The sit
// client event id is the character's own constant, shared with the code that
// raises it. The reference names the blessing by its frequent-skill entry;
// the port writes its id. The guide's own payout variable is an
// owner-approved fix (#5159): the reference keys the payout on the state's
// status alone, which the helper's first talk reopens.
func TestMatchesReferenceFingerprints(t *testing.T) {
	problems, err := scriptfp.Check(".", []string{
		"script.feature.NewbieHelper",
		"script.feature.Tutorial",
	},
		"number 8388608", "number 5182",
		`string "guideReward"`)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}
