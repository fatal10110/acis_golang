package items

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

// TestCursedLookupsFollowTheRunningWeapons: the running weapons alone say
// what is cursed. Once they are reloaded, a destroy request and the ground
// items' save both follow them, with nothing else to update.
func TestCursedLookupsFollowTheRunningWeapons(t *testing.T) {
	t.Parallel()
	const before, after = 30, 20
	srv := destroyCursedBoot(t, before)
	c := srv.Client
	objID := srv.SoleObjectID(t)
	released := srv.GiveItem(t, objID, before, 1)
	taken := srv.GiveItem(t, objID, after, 1)
	startInWorld(t, c)

	fresh, err := entity.NewCursedWeaponTable([]entity.CursedWeapon{{ItemID: after}})
	if err != nil {
		t.Fatalf("NewCursedWeaponTable() error: %v", err)
	}
	srv.CursedWeapons.Reload(fresh)

	c.Send(encodeRequestDestroyItem(taken, 1))
	assertStaticSystemMessage(t, c.Read(), serverpackets.SystemMessageCannotDiscardThisItem)
	assertNoFrame(t, c, "after the cursed-weapon refusal")
	assertItemCount(t, srv, objID, taken, 1)

	c.Send(encodeRequestDestroyItem(released, 1))
	drainUntilQuiet(t, c)
	srv.FlushItems(t)
	for _, inst := range persistedItems(t, srv, objID) {
		if inst.ObjectID == released {
			t.Fatal("the item the weapons no longer list was not destroyed")
		}
	}

	srv.SeedGroundItem(t, objID, before, 1, spawnX, spawnY, spawnZ)
	srv.SeedGroundItem(t, objID, after, 1, spawnX, spawnY, spawnZ)
	srv.FlushGroundItems(t)
	rows, err := groundRows(t, srv)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].TemplateID != before {
		t.Fatalf("items_on_ground rows = %+v, want only item %d", rows, before)
	}
}
