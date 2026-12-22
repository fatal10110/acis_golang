package cursedweapon

import (
	"sync"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/entity"
)

// onlyTable is testTable without the weapon dropped.
func onlyTable(t *testing.T, dropped int32) *entity.CursedWeaponTable {
	t.Helper()
	kept := zariche
	if dropped == zariche {
		kept = akamanah
	}
	def, ok := testTable(t).Weapon(kept)
	if !ok {
		t.Fatalf("testTable lacks weapon %d", kept)
	}
	table, err := entity.NewCursedWeaponTable([]entity.CursedWeapon{def})
	if err != nil {
		t.Fatalf("NewCursedWeaponTable: %v", err)
	}
	return table
}

// TestIsCursedTakesNoLock: request paths ask while they hold their own
// locks, so the answer must not wait on the weapons' lock.
func TestIsCursedTakesNoLock(t *testing.T) {
	m, _ := newManager(t, &fakeStore{}, time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.IsCursed(zariche) || !m.IsCursed(akamanah) || m.IsCursed(57) {
		t.Fatal("IsCursed wrong while the weapons are locked")
	}
}

// TestIsCursedDuringReload: the lookup runs beside //reload cw and follows
// the weapons it takes.
func TestIsCursedDuringReload(t *testing.T) {
	m, _ := newManager(t, &fakeStore{}, time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	both, zar := testTable(t), onlyTable(t, akamanah)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 200 {
			m.Reload(zar)
			m.Reload(both)
		}
	}()
	for range 1000 {
		if !m.IsCursed(zariche) {
			t.Error("Zariche, in both tables, is not cursed")
			break
		}
		m.IsCursed(akamanah)
	}
	wg.Wait()
	m.Reload(zar)
	if !m.IsCursed(zariche) || m.IsCursed(akamanah) {
		t.Fatalf("after the reload Zariche %v Akamanah %v, want only Zariche", m.IsCursed(zariche), m.IsCursed(akamanah))
	}
}

// TestTakeDeadOfARemovedWeapon: a reload that drops the weapon a pickup
// holds still leaves its ground item dead, to be taken out of the world
// once, though the weapon is no longer cursed.
func TestTakeDeadOfARemovedWeapon(t *testing.T) {
	m, _ := newManager(t, &fakeStore{}, time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	id, ground := droppedHeld(t, m)
	if m.TakeDead(ground.id) {
		t.Fatal("a live weapon's item is dead")
	}
	m.Reload(onlyTable(t, id))
	if m.IsCursed(id) {
		t.Fatalf("weapon %d is still cursed after the reload dropped it", id)
	}
	if !m.TakeDead(ground.id) {
		t.Fatal("the removed weapon's held item is not dead")
	}
	if m.TakeDead(ground.id) {
		t.Fatal("the dead item was taken twice")
	}
}

// TestActivateOfARemovedWeapon: the pickup that obtained the item of a
// weapon a reload has since dropped from the list is told it is dead, once.
func TestActivateOfARemovedWeapon(t *testing.T) {
	m, _ := newManager(t, &fakeStore{}, time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC))
	id, ground := droppedHeld(t, m)
	m.Reload(onlyTable(t, id))
	h := Holder{ObjectID: 1, ItemObjectID: ground.id}
	res, ok := m.Activate(id, h, always(0))
	if !ok || !res.Dead {
		t.Fatalf("Activate = %+v, %v, want dead", res, ok)
	}
	if res, ok := m.Activate(id, h, always(0)); ok {
		t.Fatalf("second Activate = %+v, want no cursed weapon", res)
	}
}
