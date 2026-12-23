package killreward

import (
	"errors"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable/attackabletest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/grounditem"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

type sequentialIDs struct{ next int32 }

func (s *sequentialIDs) NextID() (int32, error) {
	s.next++
	return s.next, nil
}

type failingIDs struct{}

func (failingIDs) NextID() (int32, error) { return 0, errors.New("id space exhausted") }

type recordingGround struct {
	dropped []task.DropOptions
	items   []*grounditem.Item
}

func (r *recordingGround) Drop(ground *grounditem.Item, opts task.DropOptions) {
	r.items = append(r.items, ground)
	r.dropped = append(r.dropped, opts)
}

// fakeGeo is a move.Geo test double whose ValidLocation is the only method
// dropRoll's scatter path relies on.
type fakeGeo struct {
	validAt func(ox, oy, oz, tx, ty, tz int) location.Location
}

func (f fakeGeo) CanMove(ox, oy, oz, tx, ty, tz int) bool { return true }
func (f fakeGeo) Height(x, y, z int) int16                { return int16(z) }
func (f fakeGeo) FindPath(origin, target location.Location) ([]location.Location, bool) {
	return nil, false
}

func (f fakeGeo) ValidLocation(ox, oy, oz, tx, ty, tz int) location.Location {
	if f.validAt != nil {
		return f.validAt(ox, oy, oz, tx, ty, tz)
	}
	return location.Location{X: tx, Y: ty, Z: tz}
}
func (f fakeGeo) Walkable(x, y, z int) bool { return true }

func (f fakeGeo) CanFly(ox, oy, oz int, _ float64, tx, ty, tz int) bool {
	return f.CanMove(ox, oy, oz, tx, ty, tz)
}

func (f fakeGeo) ValidFlyLocation(ox, oy, oz int, _ float64, tx, ty, tz int) location.Location {
	return f.ValidLocation(ox, oy, oz, tx, ty, tz)
}

type nopKiller struct {
	attackabletest.Combatant
	id int32
}

func (n nopKiller) ObjectID() int32 { return n.id }

type lootKiller struct {
	attackabletest.Combatant
	id    int32
	items map[int32]int
	herbs []int32
	// refuseHerbs models a detached character: it still satisfies the
	// receiver contract but has no consumer behind it.
	refuseHerbs bool
	// full models an inventory at its slot limit.
	full bool
}

func (l *lootKiller) RewardItemFits(int32, int) bool { return !l.full }

func (l *lootKiller) ConsumeHerb(itemID int32) bool {
	if l.refuseHerbs {
		return false
	}
	l.herbs = append(l.herbs, itemID)
	return true
}

func (l *lootKiller) ObjectID() int32 { return l.id }

func (l *lootKiller) AddRewardItem(itemID int32, count int, _ bool, nextID func() (int32, error)) bool {
	if id, err := nextID(); err != nil || id == 0 {
		return false
	}
	if l.items == nil {
		l.items = make(map[int32]int)
	}
	l.items[itemID] += count
	return true
}

func TestDropRollDropsRolledItemsAtLocation(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena", Stackable: true}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}

	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 10, Max: 10, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	r := newDropRoll(categories, nil, 1, false, rates, false, false, ids, items, ground, nil, 100, 200, 300, 45, 999)
	r.CalculateRewards(nopKiller{id: 1})

	if len(ground.items) != 1 {
		t.Fatalf("dropped %d items, want 1", len(ground.items))
	}
	got := ground.items[0]
	if got.ItemID() != 57 || got.Count() != 10 {
		t.Fatalf("dropped item = (%d, %d), want (57, 10)", got.ItemID(), got.Count())
	}
	opts := ground.dropped[0]
	if opts.X != 100 || opts.Y != 200 || opts.Z != 300 || opts.Heading != 45 {
		t.Fatalf("drop location = %+v, want (100, 200, 300, 45)", opts)
	}
	if opts.DropperID != 999 {
		t.Fatalf("DropperID = %d, want 999 (the dying NPC's object id)", opts.DropperID)
	}
}

func TestDropRollScattersDropAroundCorpseThroughGeoValidation(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena"}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}
	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 1, Max: 1, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	var gotOX, gotOY, gotOZ, gotTX, gotTY int
	geo := fakeGeo{validAt: func(ox, oy, oz, tx, ty, tz int) location.Location {
		gotOX, gotOY, gotOZ, gotTX, gotTY = ox, oy, oz, tx, ty
		return location.Location{X: 555, Y: 666, Z: 300}
	}}

	r := newDropRoll(categories, nil, 1, false, rates, false, false, ids, items, ground, geo, 100, 200, 300, 45, 999)
	r.CalculateRewards(nopKiller{id: 1})

	if gotOX != 100 || gotOY != 200 || gotOZ != 300 {
		t.Fatalf("ValidLocation origin = (%d,%d,%d), want corpse position (100,200,300)", gotOX, gotOY, gotOZ)
	}
	if d := gotTX - 100; d < -dropScatterOffset || d > dropScatterOffset {
		t.Fatalf("scattered target X = %d, want within +/-%d of 100", gotTX, dropScatterOffset)
	}
	if d := gotTY - 200; d < -dropScatterOffset || d > dropScatterOffset {
		t.Fatalf("scattered target Y = %d, want within +/-%d of 200", gotTY, dropScatterOffset)
	}
	opts := ground.dropped[0]
	if opts.X != 555 || opts.Y != 666 || opts.Z != 300 {
		t.Fatalf("drop location = %+v, want the geo-validated point (555, 666, 300)", opts)
	}
}

func TestDropRollProtectsDropToPlayerKillerForRegularDuration(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena"}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}
	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 1, Max: 1, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	killer := &lootKiller{id: 77}
	r := newDropRoll(categories, nil, 1, false, rates, false, false, ids, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(killer)

	opts := ground.dropped[0]
	if opts.ProtectOwnerID != 77 {
		t.Fatalf("ProtectOwnerID = %d, want 77 (the killing player)", opts.ProtectOwnerID)
	}
	if opts.ProtectFor != regularLootProtection {
		t.Fatalf("ProtectFor = %v, want %v for a regular mob", opts.ProtectFor, regularLootProtection)
	}
}

func TestDropRollProtectsRaidDropForLongerDuration(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena"}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}
	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 1, Max: 1, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	killer := &lootKiller{id: 77}
	r := newDropRoll(categories, nil, 1, true, rates, false, false, ids, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(killer)

	opts := ground.dropped[0]
	if opts.ProtectFor != raidLootProtection {
		t.Fatalf("ProtectFor = %v, want %v for a raid boss", opts.ProtectFor, raidLootProtection)
	}
}

func TestDropRollNonPlayerKillerGetsNoDropProtection(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena"}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}
	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 1, Max: 1, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	r := newDropRoll(categories, nil, 1, false, rates, false, false, ids, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(nopKiller{id: 1})

	opts := ground.dropped[0]
	if opts.ProtectOwnerID != 0 {
		t.Fatalf("ProtectOwnerID = %d, want 0 (no getActingPlayer() to protect)", opts.ProtectOwnerID)
	}
}

func TestDropRollSkipsSpoilWithoutPool(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 6673, Name: "spoil-item"}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}

	categories := []item.DropCategory{
		{Kind: item.DropSpoil, Chance: 100, Drops: []item.Drop{{ItemID: 6673, Min: 1, Max: 1, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	r := newDropRoll(categories, nil, 1, false, rates, false, false, ids, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(nopKiller{id: 1})

	if len(ground.items) != 0 {
		t.Fatalf("dropped %d items with a nil spoil pool, want 0", len(ground.items))
	}
}

// herbTable is a drop table holding one real herb template: the etc type is
// what decides herb handling, not the drop category it was rolled from.
func herbTable() *item.Table {
	return item.NewTable([]*item.Template{{
		ID: 8600, Name: "herb", Kind: item.KindEtcItem,
		EtcItem: &item.EtcItemDetail{Type: item.EtcItemHerb, Handler: "ItemSkills"},
	}})
}

func herbCategories() []item.DropCategory {
	return []item.DropCategory{
		{Kind: item.DropHerb, Chance: 100, Drops: []item.Drop{{ItemID: 8600, Min: 1, Max: 1, Chance: 100}}},
	}
}

func TestDropRollConsumesAutoLootHerbInsteadOfStoringIt(t *testing.T) {
	ground := &recordingGround{}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	killer := &lootKiller{id: 1}
	r := newDropRoll(herbCategories(), nil, 1, false, rates, false, true, &sequentialIDs{}, herbTable(), ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(killer)

	if len(killer.herbs) != 1 || killer.herbs[0] != 8600 {
		t.Fatalf("consumed herbs = %v, want [8600]", killer.herbs)
	}
	if len(killer.items) != 0 {
		t.Fatalf("inventory items = %v, want none: a herb never occupies a slot", killer.items)
	}
	if len(ground.items) != 0 {
		t.Fatalf("dropped %d auto-loot herbs on the ground, want 0", len(ground.items))
	}
}

// TestDropRollDropsAutoLootHerbWhenKillerCannotConsume covers the killer
// that cannot consume a herb at all — a pet or servitor kill (#1057). The
// herb has to stay obtainable rather than vanish between the roll and the
// delivery.
func TestDropRollDropsAutoLootHerbWhenKillerCannotConsume(t *testing.T) {
	ground := &recordingGround{}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	r := newDropRoll(herbCategories(), nil, 1, false, rates, false, true, &sequentialIDs{}, herbTable(), ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(nopKiller{id: 1})

	if len(ground.items) != 1 || ground.items[0].ItemID() != 8600 {
		t.Fatalf("ground items = %+v, want the unconsumable herb dropped", ground.items)
	}
}

// TestDropRollDropsAutoLootHerbWhenTheConsumerIsInactive covers a killer
// that satisfies the receiver contract but consumes nothing — a character
// whose herb consumer was unwired on detach, e.g. by logging out between the
// killing blow and reward resolution. The herb goes to the ground: storing it
// would put back the blank inventory square this whole change removes.
func TestDropRollDropsAutoLootHerbWhenTheConsumerIsInactive(t *testing.T) {
	ground := &recordingGround{}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	killer := &lootKiller{id: 1, refuseHerbs: true}
	r := newDropRoll(herbCategories(), nil, 1, false, rates, false, true, &sequentialIDs{}, herbTable(), ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(killer)

	if len(killer.herbs) != 0 {
		t.Fatalf("consumed herbs = %v, want none", killer.herbs)
	}
	if len(killer.items) != 0 {
		t.Fatalf("inventory items = %v, want none: a herb never occupies a slot", killer.items)
	}
	if len(ground.items) != 1 || ground.items[0].ItemID() != 8600 {
		t.Fatalf("ground items = %+v, want the refused herb dropped", ground.items)
	}
}

// TestDropRollStoresNonHerbTemplateFromHerbCategory pins the discriminator:
// a category tagged HERB holding an ordinary item still delivers that item the
// ordinary way instead of being consumed and discarded.
func TestDropRollStoresNonHerbTemplateFromHerbCategory(t *testing.T) {
	items := item.NewTable([]*item.Template{{
		ID: 8600, Name: "not-a-herb", Kind: item.KindEtcItem, EtcItem: &item.EtcItemDetail{},
	}})
	ground := &recordingGround{}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	killer := &lootKiller{id: 1}
	r := newDropRoll(herbCategories(), nil, 1, false, rates, false, true, &sequentialIDs{}, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(killer)

	if len(killer.herbs) != 0 {
		t.Fatalf("consumed herbs = %v, want none for a non-herb template", killer.herbs)
	}
	if got := killer.items[8600]; got != 1 {
		t.Fatalf("inventory count = %d, want 1", got)
	}
	if len(ground.items) != 0 {
		t.Fatalf("dropped %d items on the ground, want 0", len(ground.items))
	}
}

func TestDropRollAutoLootsRolledItemsIntoKillerInventory(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena", Stackable: true}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}

	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 10, Max: 10, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	killer := &lootKiller{id: 1}
	r := newDropRoll(categories, nil, 1, false, rates, true, false, ids, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(killer)

	if len(ground.items) != 0 {
		t.Fatalf("dropped %d auto-looted items on the ground, want 0", len(ground.items))
	}
	if got := killer.items[57]; got != 10 {
		t.Fatalf("auto-looted item 57 = %d, want 10", got)
	}
}

// TestDropRollAutoLootDropsItemWhenInventoryIsFull pins the capacity gate:
// an auto-looted item that does not fit the killer's inventory goes to the
// ground reserved for the killer, and no object id is spent on the refused
// inventory add.
func TestDropRollAutoLootDropsItemWhenInventoryIsFull(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena", Stackable: true}})
	ground := &recordingGround{}
	ids := &sequentialIDs{}

	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 10, Max: 10, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	killer := &lootKiller{id: 77, full: true}
	r := newDropRoll(categories, nil, 1, false, rates, true, false, ids, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(killer)

	if len(killer.items) != 0 {
		t.Fatalf("AddRewardItem stored %v into a full inventory, want nothing", killer.items)
	}
	if len(ground.items) != 1 {
		t.Fatalf("dropped %d items on the ground, want 1", len(ground.items))
	}
	if got := ground.items[0]; got.Instance.TemplateID != 57 || got.Instance.Count != 10 {
		t.Fatalf("ground item = template %d x%d, want 57 x10", got.Instance.TemplateID, got.Instance.Count)
	}
	if got := ground.items[0].ObjectID(); got != 1 {
		t.Fatalf("ground item object id = %d, want 1 (no id spent on the refused inventory add)", got)
	}
	if got := ground.dropped[0].ProtectOwnerID; got != 77 {
		t.Fatalf("ProtectOwnerID = %d, want 77 (the killer)", got)
	}
}

func TestDropRollSkipsItemOnIDExhaustion(t *testing.T) {
	items := item.NewTable([]*item.Template{{ID: 57, Name: "adena"}})
	ground := &recordingGround{}

	categories := []item.DropCategory{
		{Kind: item.DropCurrency, Chance: 100, Drops: []item.Drop{{ItemID: 57, Min: 10, Max: 10, Chance: 100}}},
	}
	rates := item.Rates{Spoil: 1, Currency: 1, Item: 1, ItemRaid: 1, Herb: 1}

	r := newDropRoll(categories, nil, 1, false, rates, false, false, failingIDs{}, items, ground, nil, 0, 0, 0, 0, 0)
	r.CalculateRewards(nopKiller{id: 1})

	if len(ground.items) != 0 {
		t.Fatalf("dropped %d items after id allocation failure, want 0", len(ground.items))
	}
}

func TestPetRewardSharesAndRoundsBeforeRateScaling(t *testing.T) {
	tests := []struct {
		name                   string
		expType                int
		petDamage, totalDamage float64
		exp                    int64
		sp                     int
		wantExp, wantSP        int
	}{
		{"damage share", -1, 1, 3, 100, 10, 33, 3},
		{"configured share", 25, 0, 1, 100, 10, 75, 8},
		{"ratio capped", 150, 0, 1, 100, 10, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exp, sp := petReward(tt.expType, tt.petDamage, tt.totalDamage, tt.exp, tt.sp)
			if exp != int64(tt.wantExp) || sp != tt.wantSP {
				t.Fatalf("petReward() = (%d, %d), want (%d, %d)", exp, sp, tt.wantExp, tt.wantSP)
			}
		})
	}
}

var _ creature.Rewarder = (*dropRoll)(nil)

func (nopKiller) Heading() int { return 0 }

func (nopKiller) Position() (x, y, z int) { return 0, 0, 0 }

func (lootKiller) Heading() int { return 0 }

func (lootKiller) Position() (x, y, z int) { return 0, 0, 0 }
