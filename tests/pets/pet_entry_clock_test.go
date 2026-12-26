package pets

import (
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// TestPetItemsEnterOnTheServerClock gives a wolf part of its owner's adena:
// the pet's stack carries the server clock's time of the gift.
func TestPetItemsEnterOnTheServerClock(t *testing.T) {
	t.Parallel()
	before := gameservertest.BootTime().UnixMilli()
	h := bootOwnerWithCollar(t, seedItem{item.AdenaID, 50})
	wolf, _ := h.spawnWolf(t)
	h.giveToPet(t, h.seededItem(t, item.AdenaID), 10)
	stack := wolf.PetInventory().ItemByTemplateID(item.AdenaID)
	if stack == nil {
		t.Fatal("the wolf carries no adena")
	}
	if at, now := stack.TimeValue(), h.srv.Now().UnixMilli(); at < before || at > now {
		t.Fatalf("the wolf's adena entered at %d, want an instant of the server clock in %d..%d", at, before, now)
	}
}
