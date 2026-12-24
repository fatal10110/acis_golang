package skill

import (
	"slices"
	"testing"
)

// TestTableFromBatchesMatchesOneList requires definitions passed in batches
// to build the table their concatenation builds: id-then-level order, with
// the entry latest in argument order winning a duplicate, whether the earlier
// one sits in the same batch or in another.
func TestTableFromBatchesMatchesOneList(t *testing.T) {
	batches := [][]Definition{
		{{ID: 7, Level: 2, Name: "a"}, {ID: 7, Level: 1, Name: "first"}},
		nil,
		{{ID: 5, Level: 1, Name: "b"}, {ID: 7, Level: 1, Name: "second"}},
		{},
		{{ID: 7, Level: 1, Name: "third"}, {ID: 7, Level: 1, Name: "last"}, {ID: 3, Level: 101, Name: "c"}},
	}
	table := NewTable(batches...)

	want := []struct {
		ref  Ref
		name string
	}{{Ref{3, 101}, "c"}, {Ref{5, 1}, "b"}, {Ref{7, 1}, "last"}, {Ref{7, 2}, "a"}}
	for _, got := range [][]Definition{table.All(), NewTable(slices.Concat(batches...)).All()} {
		if len(got) != len(want) {
			t.Fatalf("All = %d entries, want %d", len(got), len(want))
		}
		for i, def := range got {
			if (Ref{ID: def.ID, Level: def.Level}) != want[i].ref || def.Name != want[i].name {
				t.Fatalf("All[%d] = %d/%d %q, want %+v %q", i, def.ID, def.Level, def.Name, want[i].ref, want[i].name)
			}
		}
	}

	stored, _ := table.Get(5, 1)
	batches[2][0].Name = "changed after NewTable"
	if stored.Name != "b" {
		t.Fatalf("Name = %q; NewTable must not alias its batches", stored.Name)
	}
	if got := NewTable().Len(); got != 0 {
		t.Fatalf("Len of an empty table = %d, want 0", got)
	}
}
