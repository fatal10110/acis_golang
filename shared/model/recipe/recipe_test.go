package recipe

import (
	"slices"
	"testing"
)

func TestTableAll(t *testing.T) {
	t.Parallel()
	table := NewTable([]Recipe{
		{ID: 7, ItemID: 70},
		{ID: -2, ItemID: 20},
		{ID: 900000, ItemID: 90},
		{ID: 1, ItemID: 10},
		{ID: 7, ItemID: 71},
	})

	var ids []int
	for _, r := range table.All() {
		ids = append(ids, r.ID)
	}
	if want := []int{-2, 1, 7, 900000}; !slices.Equal(ids, want) {
		t.Fatalf("All() ids = %v, want %v", ids, want)
	}
	if got := table.All()[2].ItemID; got != 71 {
		t.Fatalf("All() recipe 7 item = %d, want the later row's 71", got)
	}

	var none *Table
	if got := none.All(); len(got) != 0 {
		t.Fatalf("nil table All() = %v, want none", got)
	}
}
