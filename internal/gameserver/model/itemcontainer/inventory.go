package itemcontainer

import (
	"slices"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/rs/zerolog"
)

// Paperdoll equip-array positions: the item package's Paperdoll constants
// under the names this package uses.
const (
	Under   = item.PaperdollUnder
	LEar    = item.PaperdollLEar
	REar    = item.PaperdollREar
	Neck    = item.PaperdollNeck
	LFinger = item.PaperdollLFinger
	RFinger = item.PaperdollRFinger
	Head    = item.PaperdollHead
	RHand   = item.PaperdollRHand
	LHand   = item.PaperdollLHand
	Gloves  = item.PaperdollGloves
	Chest   = item.PaperdollChest
	Legs    = item.PaperdollLegs
	Feet    = item.PaperdollFeet
	Cloak   = item.PaperdollCloak
	Face    = item.PaperdollFace
	Hair    = item.PaperdollHair
	HairAll = item.PaperdollHairAll
)

// UpdateState describes what changed about an item instance for a pending
// inventory-update notification.
type UpdateState uint8

// Update states. Values start at 1, not 0: the wire format's leading state
// code 0 is reserved for "unchanged" (never queued here, but the client's
// parser assigns it that meaning and shifts every other code accordingly).
const (
	updateUnchanged UpdateState = wireconst.InventoryUpdateUnchanged
	UpdateAdded     UpdateState = wireconst.InventoryUpdateAdded
	UpdateModified  UpdateState = wireconst.InventoryUpdateModified
	UpdateRemoved   UpdateState = wireconst.InventoryUpdateRemoved
)

var updateStateNames = [...]string{
	updateUnchanged: "UNCHANGED",
	UpdateAdded:     "ADDED",
	UpdateModified:  "MODIFIED",
	UpdateRemoved:   "REMOVED",
}

// String returns the state's item log spelling.
func (s UpdateState) String() string {
	if int(s) >= len(updateStateNames) {
		return "UNKNOWN"
	}
	return updateStateNames[s]
}

// Update is one pending inventory-change notification. Delivering it to
// the client as an actual packet is the network layer's job; Inventory
// only queues the fact that something changed, along with the instance
// state the client is shown for it, copied when the change is queued: by the
// time the update is sent the instance may have changed again or left the
// inventory.
type Update struct {
	ObjectID   int32
	TemplateID int32
	Count      int
	State      UpdateState

	EnchantLevel             int
	CustomType1, CustomType2 int
	Equipped                 bool
	// Augmentation is the augmentation id, 0 when the item has none.
	Augmentation int32
	ManaLeft     int
}

// NewUpdate returns the update reporting st as changed by state.
func NewUpdate(st item.InstanceState, state UpdateState) Update {
	u := Update{
		ObjectID:     st.ObjectID,
		TemplateID:   st.TemplateID,
		Count:        st.Count,
		State:        state,
		EnchantLevel: st.EnchantLevel,
		CustomType1:  st.CustomType1,
		CustomType2:  st.CustomType2,
		Equipped:     st.Equipped(),
		ManaLeft:     st.ManaLeft,
	}
	if st.Augmentation != nil {
		u.Augmentation = st.Augmentation.Attributes
	}
	return u
}

// Inventory is an equip-capable item container: a player or pet's own
// carried items, with PaperdollSlots equip-array positions layered on top
// of the plain Container behavior.
//
// An inventory takes the owner that computes its limits live as its Limiter
// (a player's, whose slot limit follows config and the inventoryLimit stat
// and whose weight limit follows CON, config and the weightLimit stat, or a
// pet's, whose weight limit does the same). One without a Limiter has
// neither limit.
//
// A player's inventory also ties its left hand to the right: a bow or
// fishing rod leaving the right hand takes the arrows or lure out of the
// left, and a bow put in the right hand takes its matching arrows into the
// left. Every paperdoll mutation applies that rule, so each caller reports
// the extra left-hand change among the instances it altered.
//
// mu guards paperdoll, wornTemplates, wornMask, totalWeight, updates, removed, limiter,
// itemLog and itemOwner.
// Mutable item fields are guarded by item.Instance.
type Inventory struct {
	// container holds the items. It stays unexported: a change made on it
	// directly would skip the paperdoll, the update queue and the item log.
	container *Container

	equipLocation item.Location
	// pairsHands turns the bow/rod left-hand rule on. It is set once at
	// construction and never written again.
	pairsHands bool

	mu        sync.Mutex
	paperdoll [item.PaperdollSlots]*item.Instance
	// wornTemplates holds the template each paperdoll occupant went on
	// with. It stays the occupant's template until it comes off, even when
	// a reload replaces or drops that template id from the table.
	wornTemplates [item.PaperdollSlots]*item.Template
	wornMask      int32
	totalWeight   int
	updates       []Update
	delivery      Delivery
	limiter       Limiter
	// removed holds the object ids of instances that left the inventory
	// since the last fireDelivery, which hands them to a RemovalDelivery.
	removed []int32
	// itemLog records each change to a non-stackable item, naming the
	// holder itemOwner returns; the zero logger records nothing.
	itemLog   zerolog.Logger
	itemOwner func() string
}

// SetItemLog makes inv record every add, change and removal of one of its
// non-stackable items on log (server.properties LogItems), owner naming who
// holds the inventory at that moment. owner runs with inv's lock held, so it
// must not call back into inv. The zero logger records nothing. Set it
// before Restore so the items a restore puts back on the paperdoll are
// recorded too.
func (inv *Inventory) SetItemLog(log zerolog.Logger, owner func() string) {
	inv.mu.Lock()
	inv.itemLog, inv.itemOwner = log, owner
	inv.mu.Unlock()
}

// Limiter reports how many item slots and how much carried weight an
// inventory's owner may hold right now. Both limits always apply: a weight
// limit of 0 admits no weight at all.
type Limiter interface {
	InventoryLimit() int
	WeightLimit() int
}

// SetLimiter makes limiter the source of inv's slot and weight limits. A nil
// limiter removes both.
func (inv *Inventory) SetLimiter(limiter Limiter) {
	inv.mu.Lock()
	inv.limiter = limiter
	inv.mu.Unlock()
}

// currentLimiter returns inv's limiter, or nil when it has none.
func (inv *Inventory) currentLimiter() Limiter {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return inv.limiter
}

// slotLimit returns inv's current slot limit and whether it has one. It
// asks the limiter without holding any inventory lock, so callers must not
// hold one either: the owner's limit may read the paperdoll.
func (inv *Inventory) slotLimit() (limit int, bounded bool) {
	if limiter := inv.currentLimiter(); limiter != nil {
		return limiter.InventoryLimit(), true
	}
	return 0, false
}

// weightLimit returns inv's current weight limit and whether it has one,
// under the same locking rule as slotLimit.
func (inv *Inventory) weightLimit() (limit int, bounded bool) {
	if limiter := inv.currentLimiter(); limiter != nil {
		return limiter.WeightLimit(), true
	}
	return 0, false
}

// OwnerID returns the owning character's object id, a pet's owner included.
func (inv *Inventory) OwnerID() int32 { return inv.container.OwnerID() }

// Templates returns the template table inv resolves item ids against.
func (inv *Inventory) Templates() *item.Table { return inv.container.Templates() }

// ReleasePersistence is Container.ReleasePersistence for inv's items.
func (inv *Inventory) ReleasePersistence() { inv.container.ReleasePersistence() }

// Size returns the number of item instances inv holds, worn ones included.
func (inv *Inventory) Size() int { return inv.container.Size() }

// Items returns every item instance inv holds, worn ones included, in the
// order of Container.Items.
func (inv *Inventory) Items() []*item.Instance { return inv.container.Items() }

// HasItem reports whether inv holds any instance of templateID.
func (inv *Inventory) HasItem(templateID int32) bool { return inv.container.HasItem(templateID) }

// HasItems reports whether inv holds at least one instance of every id in
// templateIDs.
func (inv *Inventory) HasItems(templateIDs ...int32) bool {
	return inv.container.HasItems(templateIDs...)
}

// HasAnyItem reports whether inv holds at least one instance of any id in
// templateIDs.
func (inv *Inventory) HasAnyItem(templateIDs ...int32) bool {
	return inv.container.HasAnyItem(templateIDs...)
}

// ItemsByTemplateID returns every instance of templateID inv holds, in the
// order of Items.
func (inv *Inventory) ItemsByTemplateID(templateID int32) []*item.Instance {
	return inv.container.ItemsByTemplateID(templateID)
}

// ItemByTemplateID returns the first instance of templateID inv holds, or
// nil if it holds none.
func (inv *Inventory) ItemByTemplateID(templateID int32) *item.Instance {
	return inv.container.ItemByTemplateID(templateID)
}

// ItemByObjectID returns the instance identified by objectID, or nil if inv
// doesn't hold it.
func (inv *Inventory) ItemByObjectID(objectID int32) *item.Instance {
	return inv.container.ItemByObjectID(objectID)
}

// ItemCount reports how many units of templateID inv holds, per
// Container.ItemCount.
func (inv *Inventory) ItemCount(templateID int32, enchantLevel int, includeEquipped bool) int {
	return inv.container.ItemCount(templateID, enchantLevel, includeEquipped)
}

// Adena returns inv's adena count.
func (inv *Inventory) Adena() int { return inv.container.Adena() }

// ValidateCapacity reports whether adding slotCount more stacks/instances
// keeps inv within its slot limit.
func (inv *Inventory) ValidateCapacity(slotCount int) bool {
	limit, bounded := inv.slotLimit()
	return slotsFit(inv.Size(), slotCount, limit, bounded)
}

// SlotsNeededForItemID reports how many slots count units of templateID
// would take once created in inv: none when a held stackable stack absorbs
// them, one for a new stackable stack, and count for a non-stackable
// template, which takes one slot per unit.
func (inv *Inventory) SlotsNeededForItemID(templateID int32, count int) int {
	tmpl, ok := inv.Templates().Get(templateID)
	if !ok {
		return count
	}
	return SlotsTaken(inv, templateID, tmpl.Stackable, count)
}

// ValidateCapacityByItemID reports whether count new units of templateID
// fit within inv's slot limit.
func (inv *Inventory) ValidateCapacityByItemID(templateID int32, count int) bool {
	return inv.ValidateCapacity(inv.SlotsNeededForItemID(templateID, count))
}

// Delivery handles a live inventory's queued updates and weight changes.
// Inventory itself retains its queue and weight calculation.
type Delivery interface {
	QueueInventoryUpdate(*Inventory)
	UpdateInventoryWeight(*Inventory)
}

// RemovalDelivery is a Delivery that also hears which instances left the
// inventory entirely: destroyed, dropped, or moved to another container.
// A partial count change of a stack that stays is not a removal. It is
// called after the mutation, with no inventory lock held.
type RemovalDelivery interface {
	InventoryItemsRemoved(inv *Inventory, objectIDs []int32)
}

// NewInventory returns an empty inventory owned by ownerID: baseLocation
// for unequipped items (e.g. item.LocationInventory), equipLocation for
// paperdoll items (e.g. item.LocationPaperdoll), resolving templates
// against templates.
func NewInventory(ownerID int32, baseLocation, equipLocation item.Location, templates *item.Table) *Inventory {
	return &Inventory{
		container:     NewContainer(ownerID, baseLocation, templates),
		equipLocation: equipLocation,
	}
}

// NewPlayerInventory returns an empty player inventory for ownerID.
func NewPlayerInventory(ownerID int32, templates *item.Table) *Inventory {
	inv := NewInventory(ownerID, item.LocationInventory, item.LocationPaperdoll, templates)
	inv.pairsHands = true
	return inv
}

// NewPlayerInventoryWithDelivery returns a player inventory that reports live
// changes through delivery and persists its items through persist.
func NewPlayerInventoryWithDelivery(ownerID int32, templates *item.Table, delivery Delivery, persist item.Persister) *Inventory {
	inv := NewPlayerInventory(ownerID, templates)
	inv.delivery = delivery
	inv.container.persist = persist
	return inv
}

// NewPetInventory returns an empty pet inventory for ownerID, the object id
// of the player the pet belongs to: a pet's items are saved under its owner,
// at the pet locations. A live pet must use NewPetInventoryWithDelivery to
// send inventory updates.
func NewPetInventory(ownerID int32, templates *item.Table) *Inventory {
	return NewInventory(ownerID, item.LocationPet, item.LocationPetEquip, templates)
}

// NewPetInventoryWithDelivery returns a pet inventory that reports live
// changes through delivery and persists its items through persist.
func NewPetInventoryWithDelivery(ownerID int32, templates *item.Table, delivery Delivery, persist item.Persister) *Inventory {
	inv := NewPetInventory(ownerID, templates)
	inv.delivery = delivery
	inv.container.persist = persist
	return inv
}

// SetEntryClock is Container.SetEntryClock of the inventory's items.
func (inv *Inventory) SetEntryClock(now func() time.Time) { inv.container.SetEntryClock(now) }

// Add adds inst to the inventory and queues an added/modified notification.
func (inv *Inventory) Add(inst *item.Instance) (result *item.Instance, absorbed bool) {
	result, absorbed = inv.container.Add(inst)
	if absorbed {
		inv.queueUpdate(result, UpdateModified)
	} else {
		inv.queueUpdate(result, UpdateAdded)
	}
	return result, absorbed
}

// AddNew creates a new instance of templateID and adds it, per
// Container.AddNew, queuing the same notification Add does.
func (inv *Inventory) AddNew(templateID int32, count int, objectID int32) *item.Instance {
	inst, ok := newInstance(inv.Templates(), templateID, count, objectID)
	if !ok {
		return nil
	}
	result, _ := inv.Add(inst)
	return result
}

// AddCreated creates count units of templateID per Container.AddCreated,
// taking an object id from nextID only for a new instance, and queues the
// same notification Add does.
func (inv *Inventory) AddCreated(templateID int32, count int, nextID func() (int32, error)) (*item.Instance, error) {
	result, joined, err := inv.container.addCreated(templateID, count, nextID)
	if result == nil {
		return nil, err
	}
	if joined {
		inv.queueUpdate(result, UpdateModified)
	} else {
		inv.queueUpdate(result, UpdateAdded)
	}
	return result, nil
}

// Restore replaces inv's current contents with persisted item rows without
// changing their locations and without queuing inventory updates. The only
// writes it schedules are those of a stackable row merged into an earlier
// stack of the same template.
func (inv *Inventory) Restore(items []*item.Instance) {
	inv.container.mu.Lock()
	defer inv.container.mu.Unlock()
	inv.mu.Lock()
	defer inv.mu.Unlock()

	inv.container.clearLocked()
	clear(inv.paperdoll[:])
	inv.wornMask = 0
	inv.totalWeight = 0
	inv.updates = nil

	// Every restored row enters the inventory at the same instant, so the
	// stored time never outlives the session that wrote it and the whole
	// restored set ties on it — leaving object id, descending, to order the
	// list the player sees on login.
	restoredAt := inv.container.nowMillis()

	for _, inst := range items {
		if inst == nil {
			continue
		}
		st := inst.Snapshot()
		switch st.Location {
		case inv.container.Location(), inv.equipLocation:
		default:
			continue
		}

		// Restoring a row is not a change to persist: the persister is
		// bound only once every row is in place, so neither the owner
		// fix-up nor an equip displacement schedules a redundant write of
		// what was just read.
		inst.EnterContainer(inv.OwnerID(), st.Location, st.LocationData, restoredAt)
		tmpl, _ := inv.Templates().Get(inst.TemplateID)
		if tmpl != nil && tmpl.Stackable {
			if held := inv.container.itemByTemplateIDLocked(inst.TemplateID); held != nil {
				// A stack merge is the exception: it changes two rows.
				// Unwritten, the absorbed row survives to be merged in
				// again on every later restore, so both the grown stack
				// and the absorbed row's delete are scheduled here. The
				// grown stack stays bound from here on, so a later row
				// displacing it from its equip slot is written too.
				held.BindPersister(inv.container.persist)
				inst.BindPersister(inv.container.persist)
				held.AddCount(st.Count)
				inst.DestroyState()
				continue
			}
		}
		inv.container.putLocked(inst)

		// totalWeight is deliberately left at 0 here: restoring only fills
		// the item set, and carried weight is computed and reported solely by
		// an explicit UpdateWeight call (as every item-list send makes).
		if st.Location != inv.equipLocation || st.LocationData < 0 || st.LocationData >= item.PaperdollSlots {
			continue
		}
		if tmpl != nil {
			inv.equipItemLocked(inst, tmpl)
		}
	}
	inv.updates = nil
	for _, inst := range inv.container.items {
		inst.BindPersister(inv.container.persist)
	}
}

// Remove removes inst from the inventory: unequipping it first if it was
// equipped, then removing it from the underlying container. isDrop
// additionally clears its ownership/location as the final step, once
// unequipping (which itself moves a formerly-equipped instance back to the
// inventory's base location) is already done — otherwise the unequip step
// would clobber the drop reset.
func (inv *Inventory) Remove(inst *item.Instance, isDrop bool) bool {
	defer inv.lockHeld()()
	return inv.removeLocked(inst, isDrop)
}

// lockHeld takes Container.mu then mu, the order Exchange takes, so the
// read-then-change steps a caller makes on a held item are atomic against
// transfers and every other mutation. The returned func releases both and
// then reports queued deliveries.
func (inv *Inventory) lockHeld() (unlock func()) {
	inv.container.mu.Lock()
	inv.mu.Lock()
	return func() {
		inv.mu.Unlock()
		inv.container.mu.Unlock()
		inv.fireDelivery()
	}
}

// removeLocked is Remove for a caller holding Container.mu then mu.
func (inv *Inventory) removeLocked(inst *item.Instance, isDrop bool) bool {
	if _, ok := inv.container.items[inst.ObjectID]; !ok {
		return false
	}
	inv.container.dropLocked(inst.ObjectID)
	for i, occupant := range inv.paperdoll {
		if occupant == inst {
			// A worn bow or rod leaving takes the left hand with it here
			// too; a caller that has to report that change unequips with
			// UnequipItem before it removes.
			inv.unequipSlotLocked(i)
		}
	}

	if isDrop {
		st := inst.Snapshot()
		inst.SetOwnerLocation(0, item.LocationVoid, st.LocationData)
	}

	st := inst.Snapshot()
	inv.logItemLocked(st, UpdateRemoved)
	inv.queueRemovedLocked(st)
	return true
}

// DestroyItem destroys count units of inst, unequipping and dequeuing it
// first when it's fully consumed and was equipped. It returns nil when inst
// is not held here. The count check and the change happen under the same
// locks a transfer takes, so units cannot be both moved and destroyed.
func (inv *Inventory) DestroyItem(inst *item.Instance, count int) *item.Instance {
	if inst == nil {
		return nil
	}
	defer inv.lockHeld()()
	if inv.container.items[inst.ObjectID] != inst {
		return nil
	}
	return destroyItemCore(inst, count, func(inst *item.Instance) bool {
		return inv.removeLocked(inst, false)
	}, func(inst *item.Instance) {
		inv.queueUpdateLocked(inst, UpdateModified)
	})
}

// DestroyByTemplateID destroys count units of the first instance of
// templateID found, per DestroyItem.
func (inv *Inventory) DestroyByTemplateID(templateID int32, count int) *item.Instance {
	return inv.DestroyItem(inv.ItemByTemplateID(templateID), count)
}

// DestroyByObjectID destroys count units of the instance identified by
// objectID, per DestroyItem.
func (inv *Inventory) DestroyByObjectID(objectID int32, count int) *item.Instance {
	return inv.DestroyItem(inv.ItemByObjectID(objectID), count)
}

// DestroyAll destroys every unit of inst, per DestroyItem.
func (inv *Inventory) DestroyAll(inst *item.Instance) *item.Instance {
	if inst == nil {
		return nil
	}
	return inv.DestroyItem(inst, inst.CountValue())
}

// DestroyAllItems destroys every item instance the inventory holds, clears
// the paperdoll, and queues a removed update for each.
//
// The item-map sweep and the paperdoll clear run in one critical section
// under Container.mu then inv.mu (the order Restore and exchange take), so
// an Add or equip racing this call either lands before it (and is destroyed
// and unequipped with everything else) or blocks until after it (and
// survives as a fresh, consistently equipped item). Clearing the two in
// separate sections would let an item added and equipped between them keep
// its paperdoll location while losing its slot.
func (inv *Inventory) DestroyAllItems() {
	inv.container.mu.Lock()
	inv.mu.Lock()
	instances := make([]*item.Instance, 0, len(inv.container.items))
	for _, inst := range inv.container.items {
		instances = append(instances, inst)
	}
	inv.container.clearLocked()
	clear(inv.paperdoll[:])
	inv.wornMask = 0
	inv.mu.Unlock()
	inv.container.mu.Unlock()

	for _, inst := range instances {
		st := inst.Snapshot()
		inst.DestroyState()
		inv.mu.Lock()
		inv.logItemLocked(st, UpdateRemoved)
		inv.queueRemovedLocked(st)
		inv.mu.Unlock()
	}
	inv.fireDelivery()
}

// SetEnchantLevel changes inst's enchant level and queues a modified
// inventory notification. It returns false when inst is absent from this
// inventory or already has level.
func (inv *Inventory) SetEnchantLevel(inst *item.Instance, level int) bool {
	if inst == nil {
		return false
	}
	defer inv.lockHeld()()
	if inv.container.items[inst.ObjectID] != inst || !inst.SetEnchantLevel(level) {
		return false
	}
	inv.queueUpdateLocked(inst, UpdateModified)
	return true
}

// SetCount sets the count of inst, a stack this inventory holds, to count,
// at least one, and queues a modified inventory notification. It returns
// false when inst is absent, count is below one or already held, or inst's
// template does not stack. The check and the change happen under the locks a
// transfer takes, so no units move between them.
func (inv *Inventory) SetCount(inst *item.Instance, count int) bool {
	if inst == nil || count < 1 {
		return false
	}
	defer inv.lockHeld()()
	if inv.container.items[inst.ObjectID] != inst {
		return false
	}
	if tmpl, ok := inv.Templates().Get(inst.TemplateID); !ok || !tmpl.Stackable {
		return false
	}
	held := inst.CountValue()
	if held == count {
		return false
	}
	inst.AddCount(count - held)
	inv.queueUpdateLocked(inst, UpdateModified)
	return true
}

// SetCustomType2 sets inst's second custom type to value and queues a
// modified inventory notification, even when the value was already set. It
// returns false when inst is absent from this inventory.
func (inv *Inventory) SetCustomType2(inst *item.Instance, value int) bool {
	if inst == nil {
		return false
	}
	defer inv.lockHeld()()
	if inv.container.items[inst.ObjectID] != inst {
		return false
	}
	inst.SetCustomType2(value)
	inv.queueUpdateLocked(inst, UpdateModified)
	return true
}

// SetAugmentation gives inst, held in this inventory, aug and queues a
// modified inventory notification. It returns false when inst is absent from
// this inventory or already augmented.
func (inv *Inventory) SetAugmentation(inst *item.Instance, aug item.Augmentation) bool {
	if inst == nil {
		return false
	}
	defer inv.lockHeld()()
	if inv.container.items[inst.ObjectID] != inst || !inst.SetAugmentation(&aug) {
		return false
	}
	inv.queueUpdateLocked(inst, UpdateModified)
	return true
}

// RemoveAugmentation takes the augmentation off inst, held in this
// inventory, and queues a modified inventory notification. It returns false
// when inst is absent from this inventory or carries none.
func (inv *Inventory) RemoveAugmentation(inst *item.Instance) bool {
	if inst == nil {
		return false
	}
	defer inv.lockHeld()()
	if inv.container.items[inst.ObjectID] != inst {
		return false
	}
	if _, ok := inst.RemoveAugmentation(); !ok {
		return false
	}
	inv.queueUpdateLocked(inst, UpdateModified)
	return true
}

// DropItem removes count units of the instance identified by objectID from
// the inventory for dropping to the ground. When the held stack is bigger
// than count, the existing stack is decremented in place and a brand new
// instance carrying just the dropped count is returned instead (using
// newObjectID as its pre-allocated world id) — matching how a partial drop
// splits off a fresh stack rather than reusing the original one's identity.
// Otherwise the whole instance is removed from the inventory and returned
// as-is (newObjectID unused). It returns nil if objectID isn't held.
func (inv *Inventory) DropItem(objectID int32, count int, newObjectID int32) *item.Instance {
	defer inv.lockHeld()()
	inst := inv.container.items[objectID]
	if inst == nil {
		return nil
	}

	st := inst.Snapshot()
	if st.Count > count {
		if _, ok := inst.ReduceCount(count); !ok {
			return nil
		}
		inv.queueUpdateLocked(inst, UpdateModified)

		tmpl, _ := inv.Templates().Get(st.TemplateID)
		var manaLeft int
		if tmpl != nil {
			manaLeft = tmpl.InitialManaLeft()
		} else {
			manaLeft = -1
		}
		return &item.Instance{ObjectID: newObjectID, TemplateID: st.TemplateID, Count: count, ManaLeft: manaLeft}
	}

	if !inv.removeLocked(inst, true) {
		return nil
	}
	return inst
}

// TransferItem moves count units from inv to target per Container.Transfer
// and queues inventory updates on inv for the source-side change, also when
// the units left inv but nextID failed them. A target inventory's Add path
// queues its own update.
func (inv *Inventory) TransferItem(objectID int32, count int, target Receiver, nextID func() (int32, error)) (result *item.Instance, freedObjectID int32, freed bool, err error) {
	if target == nil || count <= 0 {
		return nil, 0, false, nil
	}
	source := inv.ItemByObjectID(objectID)
	if source == nil {
		return nil, 0, false, nil
	}
	st := source.Snapshot()
	movedCount := min(count, st.Count)

	moving := &removalFirst{Receiver: target, inv: inv, source: source}
	result, freedObjectID, freed, err = inv.container.Transfer(objectID, count, moving, nextID)
	if result == nil && err == nil {
		return nil, 0, false, nil
	}
	if remaining := inv.ItemByObjectID(objectID); remaining != nil {
		inv.queueUpdate(remaining, UpdateModified)
	} else {
		inv.mu.Lock()
		st.Count = movedCount
		if !moving.logged {
			inv.logItemLocked(st, UpdateRemoved)
		}
		inv.queueRemovedLocked(st)
		inv.mu.Unlock()
		inv.fireDelivery()
	}
	return result, freedObjectID, freed, err
}

// removalFirst is a transfer's target that settles the source inventory's
// side of a whole moved instance just before target takes it in: a worn
// instance is taken off first (its modified change queued at the source's
// base location), then the removal is recorded, so the item log reads out of
// one inventory, then into the other.
type removalFirst struct {
	Receiver
	inv    *Inventory
	source *item.Instance
	logged bool
}

func (r *removalFirst) Add(inst *item.Instance) (*item.Instance, bool) {
	if inst == r.source {
		r.inv.mu.Lock()
		for slot, occupant := range r.inv.paperdoll {
			if occupant == inst {
				r.inv.unequipSlotLocked(slot)
			}
		}
		r.inv.logItemLocked(inst.Snapshot(), UpdateRemoved)
		r.inv.mu.Unlock()
		r.logged = true
	}
	return r.Receiver.Add(inst)
}

// ItemAt returns the instance equipped at paperdoll position slot, or nil.
func (inv *Inventory) ItemAt(slot int) *item.Instance {
	if inv == nil || slot < 0 || slot >= item.PaperdollSlots {
		return nil
	}
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return inv.paperdoll[slot]
}

// PaperdollItems returns every currently equipped instance.
func (inv *Inventory) PaperdollItems() []*item.Instance {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	var out []*item.Instance
	for _, occupant := range inv.paperdoll {
		if occupant != nil {
			out = append(out, occupant)
		}
	}
	return out
}

// IsWearingType reports whether any currently equipped weapon or armor
// contributes mask to the inventory's worn-type mask (see item.Template.Mask).
func (inv *Inventory) IsWearingType(mask int32) bool {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return inv.wornMask&mask != 0
}

// SetPaperdollItem places inst (its template is tmpl) at paperdoll
// position slot, replacing and returning whatever instance occupied it.
// Passing a nil inst clears the slot. Equipping/unequipping updates the
// occupant's own Location/LocationData and the inventory's worn-type mask;
// a two-piece chest/legs pairing only contributes its mask bit when both
// pieces share the same armor type.
func (inv *Inventory) SetPaperdollItem(slot int, inst *item.Instance, tmpl *item.Template) *item.Instance {
	inv.mu.Lock()
	defer inv.fireDelivery() // registered first, so it runs last, after the unlock
	defer inv.mu.Unlock()
	return inv.setPaperdollItemLocked(slot, inst, tmpl)
}

func (inv *Inventory) setPaperdollItemLocked(slot int, inst *item.Instance, tmpl *item.Template) *item.Instance {
	old := inv.paperdoll[slot]
	if old == inst {
		return old
	}

	if old != nil {
		oldTmpl := inv.wornTemplates[slot]
		inv.paperdoll[slot], inv.wornTemplates[slot] = nil, nil
		old.SetLocation(inv.container.Location(), 0)
		if oldTmpl != nil {
			inv.wornMask &^= oldTmpl.Mask()
		}
		inv.queueUpdateLocked(old, UpdateModified)
	}

	if inst != nil {
		inv.paperdoll[slot], inv.wornTemplates[slot] = inst, tmpl
		inst.SetLocation(inv.equipLocation, slot)
		inv.queueUpdateLocked(inst, UpdateModified)

		switch {
		case tmpl != nil && tmpl.Slot == item.SlotChest:
			if legsTmpl := inv.wornTemplates[Legs]; legsTmpl != nil && legsTmpl.Mask() == tmpl.Mask() {
				inv.wornMask |= tmpl.Mask()
			}
		case tmpl != nil && tmpl.Slot == item.SlotLegs:
			if chestTmpl := inv.wornTemplates[Chest]; chestTmpl != nil && chestTmpl.Mask() == tmpl.Mask() {
				inv.wornMask |= tmpl.Mask()
			}
		case tmpl != nil:
			inv.wornMask |= tmpl.Mask()
		}
	}

	return old
}

// EquipItem places inst (its template is tmpl) into whichever paperdoll
// position(s) its body slot maps to, resolving the slot-sharing and
// mutual-exclusion rules the client expects (a two-handed weapon clears
// the off hand except for a bow/arrow or fishing rod/lure pairing, a full
// set of formal wear clears every other equip slot, and so on). It returns
// every instance whose equip state changed as a result (the newly equipped
// item plus any implicitly unequipped ones).
//
// A bow looks its arrows up among the held items, so the equip holds
// Container.mu for reading ahead of mu, the order Restore takes them in.
func (inv *Inventory) EquipItem(inst *item.Instance, tmpl *item.Template) []*item.Instance {
	inv.container.mu.RLock()
	inv.mu.Lock()
	defer inv.fireDelivery() // registered first, so it runs last, after the unlocks
	defer inv.container.mu.RUnlock()
	defer inv.mu.Unlock()
	return inv.equipItemLocked(inst, tmpl)
}

// EquipPlayerItem is EquipItem for a player's paperdoll, which first applies
// the worn formal wear rule: while the chest slot holds a full-body dress, a
// weapon, shield or other hand item takes the dress off before going on, and
// legs, feet, gloves or a helmet cannot go on at all (refused reports that,
// with nothing changed). Its altered list includes the removed dress.
func (inv *Inventory) EquipPlayerItem(inst *item.Instance, tmpl *item.Template) (altered []*item.Instance, refused bool) {
	inv.container.mu.RLock()
	inv.mu.Lock()
	defer inv.fireDelivery() // registered first, so it runs last, after the unlocks
	defer inv.container.mu.RUnlock()
	defer inv.mu.Unlock()

	if chestTmpl := inv.wornTemplates[Chest]; chestTmpl != nil && chestTmpl.Slot == item.SlotAllDress {
		switch tmpl.Slot {
		case item.SlotLRHand, item.SlotLHand, item.SlotRHand:
			if old := inv.setPaperdollItemLocked(Chest, nil, nil); old != nil {
				altered = append(altered, old)
			}
		case item.SlotLegs, item.SlotFeet, item.SlotGloves, item.SlotHead:
			return nil, true
		}
	}
	return append(altered, inv.equipItemLocked(inst, tmpl)...), false
}

// equipItemLocked is EquipItem's body. The caller holds Container.mu (for
// reading at least) and mu. Each instance whose equip state changed is
// reported once, in the order the paperdoll changed it: an item the bow or
// rod rule moved in or out of the left hand comes just before the right-hand
// item that moved it.
func (inv *Inventory) equipItemLocked(inst *item.Instance, tmpl *item.Template) []*item.Instance {
	var altered []*item.Instance
	record := func(changed ...*item.Instance) {
		for _, c := range changed {
			if !slices.Contains(altered, c) {
				altered = append(altered, c)
			}
		}
	}
	set := func(slot int) {
		oldTmpl := inv.wornTemplates[slot]
		if old := inv.setPaperdollItemLocked(slot, inst, tmpl); old != nil && old != inst {
			record(inv.releaseOffHandLocked(slot, oldTmpl)...)
			record(old)
		}
		record(inv.pullOffHandLocked(slot, inst, tmpl)...)
		record(inst)
	}
	clearSlot := func(slot int) {
		oldTmpl := inv.wornTemplates[slot]
		if old := inv.setPaperdollItemLocked(slot, nil, nil); old != nil {
			record(inv.releaseOffHandLocked(slot, oldTmpl)...)
			record(old)
		}
	}

	switch tmpl.Slot {
	case item.SlotLRHand:
		clearSlot(LHand)
		set(RHand)

	case item.SlotLHand:
		if rhTmpl := inv.wornTemplates[RHand]; rhTmpl != nil && rhTmpl.Slot == item.SlotLRHand {
			pairedBowArrow := rhTmpl.Weapon != nil && rhTmpl.Weapon.Type == item.WeaponBow &&
				tmpl.EtcItem != nil && tmpl.EtcItem.Type == item.EtcItemArrow
			pairedRodLure := rhTmpl.Weapon != nil && rhTmpl.Weapon.Type == item.WeaponFishingRod &&
				tmpl.EtcItem != nil && tmpl.EtcItem.Type == item.EtcItemLure
			if !pairedBowArrow && !pairedRodLure {
				clearSlot(RHand)
			}
		}
		set(LHand)

	case item.SlotRHand:
		set(RHand)

	case item.SlotLEar, item.SlotREar, item.SlotLREar:
		inv.equipPaired(tmpl, LEar, REar, set)

	case item.SlotLFinger, item.SlotRFinger, item.SlotLRFinger:
		inv.equipPaired(tmpl, LFinger, RFinger, set)

	case item.SlotNeck:
		set(Neck)

	case item.SlotFullArmor:
		clearSlot(Legs)
		set(Chest)

	case item.SlotChest:
		set(Chest)

	case item.SlotLegs:
		if chestTmpl := inv.wornTemplates[Chest]; chestTmpl != nil && chestTmpl.Slot == item.SlotFullArmor {
			clearSlot(Chest)
		}
		set(Legs)

	case item.SlotFeet:
		set(Feet)

	case item.SlotGloves:
		set(Gloves)

	case item.SlotHead:
		set(Head)

	case item.SlotFace:
		if hairTmpl := inv.wornTemplates[Hair]; hairTmpl != nil && hairTmpl.Slot == item.SlotHairAll {
			clearSlot(Hair)
		}
		set(Face)

	case item.SlotHair:
		if faceTmpl := inv.wornTemplates[Face]; faceTmpl != nil && faceTmpl.Slot == item.SlotHairAll {
			clearSlot(Face)
		}
		set(Hair)

	case item.SlotHairAll:
		clearSlot(Face)
		set(Hair)

	case item.SlotUnderwear:
		set(Under)

	case item.SlotBack:
		set(Cloak)

	case item.SlotAllDress:
		clearSlot(Legs)
		clearSlot(LHand)
		clearSlot(RHand)
		clearSlot(Head)
		clearSlot(Feet)
		clearSlot(Gloves)
		set(Chest)

	default:
		// Unknown body slot: the shipped data never produces one, so this
		// is a no-op rather than a hard error.
	}

	return altered
}

func (inv *Inventory) equipPaired(tmpl *item.Template, slotA, slotB int, set func(int)) {
	switch {
	case inv.paperdoll[slotA] == nil:
		set(slotA)
	case inv.paperdoll[slotB] == nil:
		set(slotB)
	default:
		aID, bID := inv.paperdoll[slotA].TemplateID, inv.paperdoll[slotB].TemplateID
		switch tmpl.ID {
		case bID:
			set(slotA)
		case aID:
			set(slotB)
		default:
			set(slotA)
		}
	}
}

// UnequipSlot clears whatever instance occupies paperdoll position slot
// and returns it, or nil if the slot was already empty. Every equipped
// instance already records which paperdoll position it occupies
// (Instance.LocationData), so resolving that position back through the
// item's body-slot bits first is unnecessary — it always round-trips to the
// same position. The left hand a bow or rod held is cleared with it; use
// UnequipItem to learn about that change too.
func (inv *Inventory) UnequipSlot(slot int) *item.Instance {
	inv.mu.Lock()
	defer inv.fireDelivery() // registered first, so it runs last, after the unlock
	defer inv.mu.Unlock()
	changed := inv.unequipSlotLocked(slot)
	if len(changed) == 0 {
		return nil
	}
	return changed[len(changed)-1]
}

// UnequipItem takes inst off the paperdoll when it is still worn and
// returns every instance whose equip state changed, in the order the
// paperdoll changed them: a bow's or rod's arrows or lure come before the
// bow or rod itself. It returns nil when inst is not worn.
func (inv *Inventory) UnequipItem(inst *item.Instance) []*item.Instance {
	if inst == nil {
		return nil
	}
	inv.mu.Lock()
	defer inv.fireDelivery() // registered first, so it runs last, after the unlock
	defer inv.mu.Unlock()
	for slot, occupant := range inv.paperdoll {
		if occupant == inst {
			return inv.unequipSlotLocked(slot)
		}
	}
	return nil
}

// unequipSlotLocked clears paperdoll position slot and returns what it
// changed, the left hand a bow or rod held first. The caller holds mu.
func (inv *Inventory) unequipSlotLocked(slot int) []*item.Instance {
	if slot < 0 || slot >= item.PaperdollSlots {
		return nil
	}
	oldTmpl := inv.wornTemplates[slot]
	old := inv.setPaperdollItemLocked(slot, nil, nil)
	if old == nil {
		return nil
	}
	return append(inv.releaseOffHandLocked(slot, oldTmpl), old)
}

// releaseOffHandLocked applies the first half of the player's bow/rod rule
// after an item that went on with template tmpl left paperdoll position
// slot: a bow or fishing rod leaving the right hand clears the left hand. It
// returns the instance it took off, if any. The caller holds mu.
func (inv *Inventory) releaseOffHandLocked(slot int, tmpl *item.Template) []*item.Instance {
	if !inv.pairsHands || slot != RHand || tmpl == nil {
		return nil
	}
	if tmpl.Weapon == nil || (tmpl.Weapon.Type != item.WeaponBow && tmpl.Weapon.Type != item.WeaponFishingRod) {
		return nil
	}
	if off := inv.setPaperdollItemLocked(LHand, nil, nil); off != nil {
		return []*item.Instance{off}
	}
	return nil
}

// pullOffHandLocked applies the second half of the player's bow/rod rule
// after inst (its template is tmpl) went into paperdoll position slot: a
// bow in the right hand takes the held arrows of its grade into the left
// hand. It returns what it moved: the arrows, and whatever they displaced.
// The caller holds Container.mu (for reading at least) and mu.
func (inv *Inventory) pullOffHandLocked(slot int, inst *item.Instance, tmpl *item.Template) []*item.Instance {
	if !inv.pairsHands || slot != RHand || inst == nil || tmpl == nil || tmpl.Weapon == nil || tmpl.Weapon.Type != item.WeaponBow {
		return nil
	}
	arrowID, ok := arrowIDForCrystal(tmpl.Crystal)
	if !ok {
		return nil
	}
	arrows := inv.container.itemByTemplateIDLocked(arrowID)
	if arrows == nil {
		return nil
	}
	arrowTmpl, ok := inv.Templates().Get(arrowID)
	if !ok {
		return nil
	}
	var moved []*item.Instance
	if off := inv.setPaperdollItemLocked(LHand, arrows, arrowTmpl); off != nil && off != arrows {
		moved = append(moved, off)
	}
	return append(moved, arrows)
}

// UpdateWeight recomputes the inventory's total carried weight and reports
// whether it changed.
func (inv *Inventory) UpdateWeight() bool {
	weight := inv.carriedWeight()

	inv.mu.Lock()
	if inv.totalWeight == weight {
		inv.mu.Unlock()
		return false
	}
	inv.totalWeight = weight
	delivery := inv.delivery
	inv.mu.Unlock()
	if delivery != nil {
		delivery.UpdateInventoryWeight(inv)
	}
	return true
}

// TotalWeight returns the inventory's last-computed total carried weight.
func (inv *Inventory) TotalWeight() int {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return inv.totalWeight
}

// carriedWeight sums the weight of every item inv holds now.
func (inv *Inventory) carriedWeight() int {
	inv.container.mu.RLock()
	defer inv.container.mu.RUnlock()
	return inv.carriedWeightLocked()
}

// carriedWeightLocked is carriedWeight for a caller holding Container.mu.
func (inv *Inventory) carriedWeightLocked() int {
	weight := 0
	for _, inst := range inv.container.items {
		if tmpl, ok := inv.container.templates.Get(inst.TemplateID); ok {
			weight += int(tmpl.Weight) * inst.Snapshot().Count
		}
	}
	return weight
}

// ValidateWeight reports whether adding weight more keeps the inventory
// within its weight limit: its Limiter's, or WeightLimit, where 0 means
// unlimited. It weighs what inv holds now rather than the last weight
// UpdateWeight delivered, which trails item changes until the next update.
func (inv *Inventory) ValidateWeight(weight int) bool {
	limit, bounded := inv.weightLimit()
	if !bounded {
		return true
	}
	return inv.carriedWeight()+weight <= limit
}

// SlotsNeededFor reports how many capacity slots adding inst (of template
// tmpl) would consume: 0 when it merges into an existing stack or is a
// herb (herbs are used instantly and never actually occupy a slot), 1
// otherwise.
func (inv *Inventory) SlotsNeededFor(inst *item.Instance, tmpl *item.Template) int {
	if tmpl.EtcItem != nil && tmpl.EtcItem.Type == item.EtcItemHerb {
		return 0
	}
	return SlotsTaken(inv, inst.TemplateID, tmpl.Stackable, 1)
}

func arrowIDForCrystal(crystal item.CrystalType) (int32, bool) {
	switch crystal {
	case item.CrystalNone:
		return 17, true
	case item.CrystalD:
		return 1341, true
	case item.CrystalC:
		return 1342, true
	case item.CrystalB:
		return 1343, true
	case item.CrystalA:
		return 1344, true
	case item.CrystalS:
		return 1345, true
	default:
		return 0, false
	}
}

// FindArrowForBow returns the instance of the arrow matching bowCrystal
// currently held, or nil if the inventory holds none.
func (inv *Inventory) FindArrowForBow(bowCrystal item.CrystalType) *item.Instance {
	arrowID, ok := arrowIDForCrystal(bowCrystal)
	if !ok {
		return nil
	}
	return inv.ItemByTemplateID(arrowID)
}

// DrainUpdates returns every pending inventory-change notification queued
// since the last DrainUpdates call, then clears the queue. Delivering
// these as an actual client packet is the network layer's job.
func (inv *Inventory) DrainUpdates() []Update {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	out := inv.updates
	inv.updates = nil
	return out
}

// BuildAndDrainUpdates snapshots inv's items and drains the pending-update
// queue in one critical section, then passes the snapshot to build with no
// lock held. Used where a full-list snapshot must double as the update
// checkpoint, e.g. sending PetItemList on discover.
//
// Taking the snapshot and the drain together keeps a concurrent change (the
// auto-feed ticker, a trade partner's give) from landing between them and
// being lost: it is either inside the snapshot and drained, or queued after
// it and delivered by the next tick. build runs unlocked, so it may call back
// into inv. If build fails (e.g. a persisted item whose template never
// loaded), the drained updates go back ahead of any queued since, so nothing
// is thrown away unsent.
func (inv *Inventory) BuildAndDrainUpdates(build func(items []*item.Instance) error) error {
	inv.container.mu.RLock()
	inv.mu.Lock()
	items := inv.container.itemsLocked()
	drained := inv.updates
	inv.updates = nil
	inv.mu.Unlock()
	inv.container.mu.RUnlock()

	if err := build(items); err != nil {
		inv.requeueUpdates(drained)
		return err
	}
	return nil
}

// requeueUpdates puts drained back at the head of the queue and folds the
// updates queued since into it with the usual coalescing.
func (inv *Inventory) requeueUpdates(drained []Update) {
	if len(drained) == 0 {
		return
	}
	inv.mu.Lock()
	defer inv.fireDelivery() // registered first, so it runs last, after the unlock
	defer inv.mu.Unlock()
	newer := inv.updates
	inv.updates = drained
	for _, u := range newer {
		inv.queueUpdateRecordLocked(u)
	}
}

// HasUpdates reports whether any inventory-change notifications are queued.
func (inv *Inventory) HasUpdates() bool {
	inv.mu.Lock()
	defer inv.mu.Unlock()
	return len(inv.updates) != 0
}

func (inv *Inventory) queueUpdate(inst *item.Instance, state UpdateState) {
	inv.mu.Lock()
	defer inv.fireDelivery() // registered first, so it runs last, after the unlock
	defer inv.mu.Unlock()
	inv.queueUpdateLocked(inst, state)
}

func (inv *Inventory) queueUpdateLocked(inst *item.Instance, state UpdateState) {
	if inst == nil {
		return
	}
	inv.queueStateLocked(inst.Snapshot(), state)
}

// queueStateLocked queues and logs st changing by state.
func (inv *Inventory) queueStateLocked(st item.InstanceState, state UpdateState) {
	inv.logItemLocked(st, state)
	inv.queueUpdateRecordLocked(NewUpdate(st, state))
}

func (inv *Inventory) queueUpdateRecordLocked(update Update) {
	// Coalesce a repeated update for the same stackable instance and state
	// (e.g. several count changes in a row) into the latest count instead of
	// letting the queue grow unbounded; any other update is appended as its
	// own entry.
	tmpl, _ := inv.Templates().Get(update.TemplateID)
	if tmpl != nil && tmpl.Stackable {
		for i, u := range inv.updates {
			if u.ObjectID == update.ObjectID && u.State == update.State {
				inv.updates[i].Count = update.Count
				return
			}
		}
	}
	inv.updates = append(inv.updates, update)
}

// queueRemovedLocked queues the removed update of st, an instance that left
// the inventory with st.Count units, and records its object id for the next
// fireDelivery. A removed item is never reported worn: it is taken off before
// it leaves. Callers write the removal's item log record themselves.
func (inv *Inventory) queueRemovedLocked(st item.InstanceState) {
	update := NewUpdate(st, UpdateRemoved)
	update.Equipped = false
	inv.queueUpdateRecordLocked(update)
	inv.removed = append(inv.removed, st.ObjectID)
}

// logItemLocked writes the item log record of st changing by state, when st
// is a non-stackable item and the log is on.
func (inv *Inventory) logItemLocked(st item.InstanceState, state UpdateState) {
	e := inv.itemLog.Info()
	if e == nil {
		return
	}
	tmpl, ok := inv.Templates().Get(st.TemplateID)
	if !ok || tmpl.Stackable {
		e.Discard()
		return
	}
	var owner string
	if inv.itemOwner != nil {
		owner = inv.itemOwner()
	}
	e.Str("owner", owner).
		Int32("owner_id", inv.OwnerID()).
		Str("item", tmpl.Name).
		Int32("object_id", st.ObjectID).
		Int32("item_id", st.TemplateID).
		Str("location", st.Location.String()).
		Int("count", st.Count).
		Int("enchant", st.EnchantLevel).
		Msg(state.String())
}

// fireDelivery reports a queued update after a mutation, then the instances
// that left since the last call. It reads delivery under the lock and calls
// it outside so the delivery can inspect inv safely.
func (inv *Inventory) fireDelivery() {
	inv.mu.Lock()
	delivery := inv.delivery
	pending := len(inv.updates) > 0
	removed := inv.removed
	inv.removed = nil
	inv.mu.Unlock()
	if delivery == nil {
		return
	}
	if pending {
		delivery.QueueInventoryUpdate(inv)
	}
	if rd, ok := delivery.(RemovalDelivery); ok && len(removed) > 0 {
		rd.InventoryItemsRemoved(inv, removed)
	}
}

// SharedReuseGroup returns the shared reuse group of the item inv holds under
// objectID: its etc item's group, or -1 for any other item. held is false when
// inv, which may be nil, holds no such item.
func (inv *Inventory) SharedReuseGroup(objectID int32) (group int32, held bool) {
	if inv == nil {
		return 0, false
	}
	inst := inv.ItemByObjectID(objectID)
	if inst == nil {
		return 0, false
	}
	tmpl, ok := inv.Templates().Get(inst.TemplateID)
	if !ok || tmpl.EtcItem == nil {
		return -1, true
	}
	return tmpl.EtcItem.SharedReuseGroup, true
}
