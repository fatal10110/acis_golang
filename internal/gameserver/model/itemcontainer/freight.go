package itemcontainer

import (
	"time"

	"github.com/fatal10110/acis_golang/internal/commons/hashorder"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// Freight is a player's freight container: items ordered from a merchant
// for pickup at a specific castle town. Unlike a plain Container, its
// contents are filtered by the town it is used from — an item deposited
// before per-town freight existed (LocationData 0) stays visible everywhere,
// but everything else only shows up at its own town.
//
// Freight itself answers only what concerns every item regardless of town,
// which restore and persistence need. Whatever a player sees or moves goes
// through At, the freight as used from one town.
type Freight struct {
	// container holds the items of every town. It stays unexported: a
	// lookup or change made on it directly would ignore the town.
	container *Container
}

// NewFreightWithPersister returns an empty freight container whose items
// persist through persist. limit reports how many item stacks/instances one
// town's view of it may hold, as NewContainerWithPersister's does.
func NewFreightWithPersister(ownerID int32, templates *item.Table, persist item.Persister, limit func() int) *Freight {
	return &Freight{container: NewContainerWithPersister(ownerID, item.LocationFreight, templates, persist, limit)}
}

// OwnerID returns the owning character's object id.
func (f *Freight) OwnerID() int32 { return f.container.OwnerID() }

// SetEntryClock is Container.SetEntryClock of the freight's items.
func (f *Freight) SetEntryClock(now func() time.Time) { f.container.SetEntryClock(now) }

// Items returns the items of every town, in the order of Container.Items.
func (f *Freight) Items() []*item.Instance { return f.container.Items() }

// Restore is Container.Restore of the freight's rows, whatever their town.
func (f *Freight) Restore(items []*item.Instance) { f.container.Restore(items) }

// ReleasePersistence is Container.ReleasePersistence for the items of every
// town.
func (f *Freight) ReleasePersistence() { f.container.ReleasePersistence() }

// TownFreight is a freight used from one town: what a deposit, withdrawal or
// package moves items into or out of.
//
// The town is a castle town id, zero meaning none is selected. Size and
// ItemByTemplateID treat zero as a wildcard; Items and ItemByObjectID take
// only untagged items then.
type TownFreight struct {
	container *Container
	town      int
}

// At returns f as used from town.
func (f *Freight) At(town int) TownFreight { return TownFreight{container: f.container, town: town} }

// OwnerID returns the owning character's object id.
func (t TownFreight) OwnerID() int32 { return t.container.OwnerID() }

// listed reports whether town's withdrawal list shows inst.
func listed(inst *item.Instance, town int) bool {
	st := inst.Snapshot()
	return st.LocationData == 0 || st.LocationData == town
}

// visible reports whether inst counts and merges at town.
func visible(inst *item.Instance, town int) bool {
	return town == 0 || listed(inst, town)
}

// Size returns the number of items visible at t's town.
func (t TownFreight) Size() int {
	t.container.mu.RLock()
	defer t.container.mu.RUnlock()
	n := 0
	for _, inst := range t.container.items {
		if visible(inst, t.town) {
			n++
		}
	}
	return n
}

// Items returns untagged items plus those tagged for t's town. A zero town
// lists only untagged items; it is not a wildcard.
//
// The items come in the order the freight withdrawal list shows them: that
// of a plain hash table filled with them in container order and holding
// just them, each filed under 31 plus its object id.
func (t TownFreight) Items() []*item.Instance {
	t.container.mu.RLock()
	defer t.container.mu.RUnlock()
	out := make([]*item.Instance, 0, len(t.container.items))
	for _, inst := range t.container.items {
		if listed(inst, t.town) {
			out = append(out, inst)
		}
	}
	sortContainerOrder(out)
	hashorder.SortMap(out, func(inst *item.Instance) int32 { return 31 + inst.ObjectID })
	return out
}

// ItemByObjectID returns the instance identified by objectID when t's town
// lists it (Items), or nil: an item tagged for another town is not withdrawn
// here, even named by its object id.
func (t TownFreight) ItemByObjectID(objectID int32) *item.Instance {
	t.container.mu.RLock()
	defer t.container.mu.RUnlock()
	inst := t.container.items[objectID]
	if inst == nil || !listed(inst, t.town) {
		return nil
	}
	return inst
}

// Transfer is Container.Transfer of an item t's town lists; any other
// objectID moves nothing. An item's town tag is fixed while it stays in the
// freight, so the check holds through the move.
func (t TownFreight) Transfer(objectID int32, count int, target Receiver, nextID func() (int32, error)) (result *item.Instance, freedObjectID int32, freed bool, err error) {
	if t.ItemByObjectID(objectID) == nil {
		return nil, 0, false, nil
	}
	return t.container.Transfer(objectID, count, target, nextID)
}

// ItemByTemplateID returns the first instance of templateID visible at t's
// town, or nil.
func (t TownFreight) ItemByTemplateID(templateID int32) *item.Instance {
	t.container.mu.RLock()
	defer t.container.mu.RUnlock()
	return t.itemByTemplateIDLocked(templateID)
}

// itemByTemplateIDLocked returns the instance of templateID visible at t's
// town that comes first in byContainerOrder. Every "which stack of this
// template?" question the freight container answers goes through here — the
// lookup and the deposit merge target alike — so a deposit can't grow one
// stack while a lookup names another. It scans for the best candidate rather
// than sorting the whole container, matching Container.itemByTemplateIDLocked.
func (t TownFreight) itemByTemplateIDLocked(templateID int32) *item.Instance {
	var best orderedItem
	for _, inst := range t.container.items {
		if inst.TemplateID != templateID || !visible(inst, t.town) {
			continue
		}
		if cand := keyed(inst); best.inst == nil || byContainerOrder(cand, best) < 0 {
			best = cand
		}
	}
	return best.inst
}

// Add adds inst to the freight contents visible at t's town, absorbing it
// into a visible stack of the same template per Container.Add (including
// resetting an absorbed inst as destroyed).
func (t TownFreight) Add(inst *item.Instance) (result *item.Instance, absorbed bool) {
	t.container.mu.Lock()
	defer t.container.mu.Unlock()

	tmpl, _ := t.container.templates.Get(inst.TemplateID)
	if tmpl != nil && tmpl.Stackable {
		if old := t.itemByTemplateIDLocked(inst.TemplateID); old != nil {
			old.AddCount(inst.Snapshot().Count)
			inst.DestroyState()
			return old, true
		}
	}

	t.enterLocked(inst)
	return inst, false
}

// enterLocked makes inst one of the freight's items, tagged with t's town.
// The caller holds the container's mu.
func (t TownFreight) enterLocked(inst *item.Instance) {
	inst.BindPersister(t.container.persist)
	inst.EnterContainer(t.container.ownerID, t.container.location, max(t.town, 0), t.container.nowMillis())
	t.container.putLocked(inst)
}

// AddCreated creates count units of templateID per Container.AddCreated,
// joining a stack visible at t's town or else starting one tagged with it.
// nextID is asked for an id only for a new instance.
func (t TownFreight) AddCreated(templateID int32, count int, nextID func() (int32, error)) (*item.Instance, error) {
	tmpl, ok := t.container.templates.Get(templateID)
	if !ok || nextID == nil {
		return nil, nil
	}
	t.container.mu.Lock()
	defer t.container.mu.Unlock()
	if tmpl.Stackable {
		if held := t.itemByTemplateIDLocked(templateID); held != nil {
			held.AddCount(max(count, 1))
			return held, nil
		}
	}
	id, err := nextID()
	if err != nil {
		return nil, err
	}
	if id == 0 {
		return nil, errNoObjectID
	}
	inst := buildInstance(tmpl, count, id)
	t.enterLocked(inst)
	return inst, nil
}

// ValidateCapacity is Container.ValidateCapacity counting only what is
// visible at t's town.
func (t TownFreight) ValidateCapacity(slotCount int) bool {
	if t.container.limit == nil {
		return true
	}
	return slotsFit(t.Size(), slotCount, t.container.limit(), true)
}
