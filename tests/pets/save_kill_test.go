package pets

import (
	"context"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestKillBetweenOwnerAndPetSaves takes the database away for good, as a
// killed process would, once one of the two lanes a save of an owner with a
// living pet uses has drained and while the other still holds its write. The
// owner's row and the pet's are written on lanes of their own, in no order
// between them, so either one is found saved without the other, after a
// logout as after an autosave.
func TestKillBetweenOwnerAndPetSaves(t *testing.T) {
	t.Parallel()
	const staleSP, liveHP = 1, 37
	for _, tc := range []struct {
		name   string
		logout bool
		// petLands has the pet's lane drain before the kill, and the
		// owner's not; otherwise it is the other way round.
		petLands bool
	}{
		{name: "logout, owner saved", logout: true},
		{name: "logout, pet saved", logout: true, petLands: true},
		{name: "autosave, owner saved"},
		{name: "autosave, pet saved", petLands: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fault := &dbtest.Fault{}
			h := bootOwnerWithCollarOpts(t, []gameservertest.Option{gameservertest.WithDBFault(fault)})
			if persist.LaneIndex(h.ownerID) == persist.LaneIndex(h.collarID) {
				t.Fatalf("owner %d and collar %d share a persistence lane; the scenario needs distinct lanes", h.ownerID, h.collarID)
			}
			ctx := context.Background()
			pet, _ := h.spawnWolf(t)
			pet.SetHP(liveHP)
			h.srv.FlushPersistence(t)
			if _, err := h.srv.DB.ExecContext(ctx, "UPDATE characters SET sp = ? WHERE obj_Id = ?", staleSP, h.ownerID); err != nil {
				t.Fatal(err)
			}

			lands, killed := h.ownerID, h.collarID
			if tc.petLands {
				lands, killed = killed, lands
			}
			release := h.srv.HoldPersistenceLane(t, killed)
			if tc.logout {
				if err := h.client.Close(); err != nil {
					t.Fatal(err)
				}
				h.srv.AdvanceUntil(t, "owner left the world", func() bool {
					_, ok := h.srv.State.Player(h.ownerID)
					return !ok
				})
			} else {
				h.srv.QueueAutosave()
			}
			// Holding the other lane too waits for all it had queued.
			h.srv.HoldPersistenceLane(t, lands)()
			fault.Arm()
			release()
			h.srv.FlushPersistence(t)

			var sp, petRows int
			if err := h.srv.DB.QueryRowContext(ctx, "SELECT sp FROM characters WHERE obj_Id = ?", h.ownerID).Scan(&sp); err != nil {
				t.Fatal(err)
			}
			if err := h.srv.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM pets WHERE item_obj_id = ? AND curHp = ?", h.collarID, liveHP).Scan(&petRows); err != nil {
				t.Fatal(err)
			}
			if ownerSaved, petSaved := sp != staleSP, petRows == 1; ownerSaved == tc.petLands || petSaved != tc.petLands {
				t.Fatalf("owner saved = %v, pet saved = %v (sp %d), want %v, %v", ownerSaved, petSaved, sp, !tc.petLands, tc.petLands)
			}
		})
	}
}
