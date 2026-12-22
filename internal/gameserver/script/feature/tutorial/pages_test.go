package tutorial

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/scriptpages"
)

// TestPagesAreInTheDatapack requires every page each feature names to be a
// page of its own datapack directory. The datapack does not ship three of
// the tutorial's: the tutorial window shows its missing-page notice for
// those. The helper's advice page suffixes are fragments appended to a
// guide's page stem.
func TestPagesAreInTheDatapack(t *testing.T) {
	idx, err := scriptpages.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file, dir string
		exempt    []string
	}{
		{"tutorial.go", "feature/Tutorial", []string{"tutorial_07.htm", "tutorial_07a.htm", "tutorial_14.htm"}},
		{"newbiehelper.go", "feature/NewbieHelper", []string{"002.htm", "_f05.htm", "_f10.htm", "_f15.htm", "_f20.htm", "_m07.htm", "_m14.htm", "_m20.htm"}},
	} {
		t.Run(c.file, func(t *testing.T) {
			problems, err := scriptpages.CheckFiles(idx, ".", c.dir, []string{c.file}, c.exempt...)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range problems {
				t.Error(p)
			}
		})
	}
}
