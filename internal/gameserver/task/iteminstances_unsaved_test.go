package task

import (
	"context"
	"errors"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// flushFunc is an ItemFlusher made of a function.
type flushFunc func() error

func (f flushFunc) Flush(context.Context, item.FlushBatch) error { return f() }

// TestUnsavedListsOutstandingItemsOfATemplate: an item is listed from its
// change until its row holds it, while its write runs and after it failed
// included, in its newest state; other templates' items are not.
func TestUnsavedListsOutstandingItemsOfATemplate(t *testing.T) {
	var instances *ItemInstances
	var during []item.InstanceState
	err := errors.New("refused")
	instances = NewItemInstances(flushFunc(func() error {
		during = instances.Unsaved(10)
		return err
	}), item.NewTable(nil), nil, persist.NewOrder(), zerolog.Nop())
	ticket := &item.Instance{ObjectID: 1, TemplateID: 10, OwnerID: 7, Count: 1, Location: item.LocationInventory}
	instances.Add(ticket)
	instances.Add(&item.Instance{ObjectID: 2, TemplateID: 11, OwnerID: 7, Count: 1, Location: item.LocationInventory})

	require := func(what string, got []item.InstanceState, count int) {
		t.Helper()
		if len(got) != 1 || got[0].ObjectID != 1 || got[0].Count != count {
			t.Fatalf("%s: unsaved = %+v, want item 1 counting %d", what, got, count)
		}
	}
	require("changed", instances.Unsaved(10), 1)
	if instances.Save(context.Background()) == nil {
		t.Fatal("the refused save reported no error")
	}
	require("during the write", during, 1)
	ticket.DestroyState()
	require("after it failed, destroyed since", instances.Unsaved(10), 0)

	err = nil
	if err := instances.Save(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := instances.Unsaved(10); len(got) != 0 {
		t.Fatalf("saved: unsaved = %+v, want none", got)
	}
}
