package sql

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
)

// TestClanInsertsRunAgain runs a clan's and a sub-unit's insert a second time,
// as a write that landed unreported is. Neither is refused, and the level and
// reputation the clan gained in between stay.
func TestClanInsertsRunAgain(t *testing.T) {
	ctx := context.Background()
	store := NewClanStore(sqltest.SharedDB(t))
	const clanID, lord int32 = 0x20000021, 0x20000031
	row := clan.Row{ID: clanID, Name: "Knights", LeaderID: lord}
	subunit := clan.SubunitRow{ClanID: clanID, SubPledge: clan.SubPledge{ID: clan.SubunitRoyal1, Name: "Guards"}}
	gained := row
	gained.Reputation = 700

	for _, step := range []struct {
		name string
		run  func() error
	}{
		{"insert clan", func() error { return store.InsertClan(ctx, row) }},
		{"insert sub-unit", func() error { return store.InsertSubunit(ctx, subunit) }},
		{"raise level", func() error { return store.UpdateLevel(ctx, clanID, 6) }},
		{"gain reputation", func() error { return store.UpdateClan(ctx, gained) }},
		{"insert clan again", func() error { return store.InsertClan(ctx, row) }},
		{"insert sub-unit again", func() error { return store.InsertSubunit(ctx, subunit) }},
	} {
		if err := step.run(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
	}

	snap, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var clans []clan.Row
	for _, r := range snap.Clans {
		if r.ID == clanID {
			clans = append(clans, r)
		}
	}
	if len(clans) != 1 || clans[0].Name != "Knights" || clans[0].Level != 6 || clans[0].Reputation != 700 {
		t.Fatalf("stored clans = %+v, want one Knights at level 6 with 700 reputation", clans)
	}
	var subunits []clan.SubunitRow
	for _, r := range snap.Subunits {
		if r.ClanID == clanID {
			subunits = append(subunits, r)
		}
	}
	if len(subunits) != 1 || subunits[0] != subunit {
		t.Fatalf("stored sub-units = %+v, want only %+v", subunits, subunit)
	}
}
