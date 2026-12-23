package itemcontainer

import (
	"github.com/fatal10110/acis_golang/internal/commons/hashorder"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// Freight is a player's freight container: items ordered from a merchant
// for pickup at a specific castle town. Unlike a plain Container, its
// contents are filtered by the town it is used from — an item deposited
// before per-town freight existed (LocationData 0) stays visible everywhere,
// but everything else only shows up at its own town.
//
// The town is an argument, a castle town id with zero meaning none is
// selected. VisibleSize and ItemByTemplateID treat zero as a wildcard;
// VisibleItems and ItemByObjectID take only untagged items then.
//
// Freight provides its own town-taking Add, AddNew, AddCreated,
// ItemByTemplateID, ItemByObjectID, Transfer and ValidateCapacity in place of
// the embedded Container's, so it is not a Receiver by itself: At gives the
// one for a town. The embedded Container's Items/Size/ItemsByTemplateID still
// see every item regardless of town, which restore/persistence code needs.
type Freight struct {
	*Container
}

// NewFreightWithPersister returns an empty freight container whose items
// persist through persist. limit reports how many item stacks/instances one
// town's view of it may hold, as NewContainerWithPersister's does.
func NewFreightWithPersister(ownerID int32, templates *item.Table, persist item.Persister, limit func() int) *Freight {
	return &Freight{Container: NewContainerWithPersister(ownerID, item.LocationFreight, templates, persist, limit)}
}

// TownFreight is a freight used from one town: what a deposit, withdrawal or
// package moves items into or out of.
type TownFreight struct {
	freight *Freight
	town    int
}

// At returns f as used from town.
func (f *Freight) At(town int) TownFreight { return TownFreight{freight: f, town: town} }

// OwnerID returns the owning character's object id.
func (t TownFreight) OwnerID() int32 { return t.freight.OwnerID() }

// ItemByObjectID is Freight.ItemByObjectID at t's town.
func (t TownFreight) ItemByObjectID(objectID int32) *item.Instance {
	return t.freight.ItemByObjectID(t.town, objectID)
}

// ItemByTemplateID is Freight.ItemByTemplateID at t's town.
func (t TownFreight) ItemByTemplateID(templateID int32) *item.Instance {
	return t.freight.ItemByTemplateID(t.town, templateID)
}

// Add is Freight.Add at t's town.
func (t TownFreight) Add(inst *item.Instance) (result *item.Instance, absorbed bool) {
	return t.freight.Add(t.town, inst)
}

// AddCreated is Freight.AddCreated at t's town.
func (t TownFreight) AddCreated(templateID int32, count int, nextID func() (int32, error)) (*item.Instance, error) {
	return t.freight.AddCreated(t.town, templateID, count, nextID)
}

// Transfer is Freight.Transfer at t's town.
func (t TownFreight) Transfer(objectID int32, count int, target Receiver, nextID func() (int32, error)) (result *item.Instance, freedObjectID int32, freed bool, err error) {
	return t.freight.Transfer(t.town, objectID, count, target, nextID)
}

// ValidateCapacity is Freight.ValidateCapacity at t's town.
func (t TownFreight) ValidateCapacity(slotCount int) bool {
	return t.freight.ValidateCapacity(t.town, slotCount)
}

// listed reports whether town's withdrawal list shows inst.
func listed(inst *item.Instance, town int) bool {
	st := inst.Snapshot()
	return st.LocationData == 0 || st.LocationData == town
}

// visible reports whether inst counts and merges at town.
func visible(inst *item.Instance, town int) bool {
	return town == 0 || listed(inst, town)
}

// VisibleSize returns the number of items visible at town.
func (f *Freight) VisibleSize(town int) int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	n := 0
	for _, inst := range f.items {
		if visible(inst, town) {
			n++
		}
	}
	return n
}

// VisibleItems returns untagged items plus those tagged for town. A zero town
// lists only untagged items; it is not a wildcard.
//
// The items come in the order the freight withdrawal list shows them: that
// of a plain hash table filled with them in container order and holding
// just them, each filed under 31 plus its object id.
func (f *Freight) VisibleItems(town int) []*item.Instance {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]*item.Instance, 0, len(f.items))
	for _, inst := range f.items {
		if listed(inst, town) {
			out = append(out, inst)
		}
	}
	sortContainerOrder(out)
	hashorder.SortMap(out, func(inst *item.Instance) int32 { return 31 + inst.ObjectID })
	return out
}

// ItemByObjectID returns the instance identified by objectID when town lists
// it (VisibleItems), or nil: an item tagged for another town is not withdrawn
// here, even named by its object id.
func (f *Freight) ItemByObjectID(town int, objectID int32) *item.Instance {
	f.mu.RLock()
	defer f.mu.RUnlock()
	inst := f.items[objectID]
	if inst == nil || !listed(inst, town) {
		return nil
	}
	return inst
}

// Transfer is Container.Transfer of an item town lists; any other objectID
// moves nothing. An item's town tag is fixed while it stays in the
// freight, so the check holds through the move.
func (f *Freight) Transfer(town int, objectID int32, count int, target Receiver, nextID func() (int32, error)) (result *item.Instance, freedObjectID int32, freed bool, err error) {
	if f.ItemByObjectID(town, objectID) == nil {
		return nil, 0, false, nil
	}
	return f.Container.Transfer(objectID, count, target, nextID)
}

// ItemByTemplateID returns the first instance of templateID visible at town,
// or nil.
func (f *Freight) ItemByTemplateID(town int, templateID int32) *item.Instance {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.itemByTemplateIDLocked(town, templateID)
}

// itemByTemplateIDLocked returns the instance of templateID visible at town that
// comes first in byContainerOrder. Every "which stack of this template?"
// question the freight container answers goes through here — the lookup and
// the deposit merge target alike — so a deposit can't grow one stack while a
// lookup names another. It scans for the best candidate rather than sorting
// the whole container, matching Container.itemByTemplateIDLocked.
func (f *Freight) itemByTemplateIDLocked(town int, templateID int32) *item.Instance {
	var best orderedItem
	for _, inst := range f.items {
		if inst.TemplateID != templateID || !visible(inst, town) {
			continue
		}
		if cand := keyed(inst); best.inst == nil || byContainerOrder(cand, best) < 0 {
			best = cand
		}
	}
	return best.inst
}

// Add adds inst to town's visible freight contents,
// absorbing it into a visible stack of the same template per Container.Add
// (including resetting an absorbed inst as destroyed).
func (f *Freight) Add(town int, inst *item.Instance) (result *item.Instance, absorbed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	tmpl, _ := f.templates.Get(inst.TemplateID)
	if tmpl != nil && tmpl.Stackable {
		if old := f.itemByTemplateIDLocked(town, inst.TemplateID); old != nil {
			old.AddCount(inst.Snapshot().Count)
			inst.DestroyState()
			return old, true
		}
	}

	f.enterLocked(town, inst)
	return inst, false
}

// enterLocked makes inst one of f's items, tagged with town. The caller
// holds f.mu.
func (f *Freight) enterLocked(town int, inst *item.Instance) {
	locData := 0
	if town > 0 {
		locData = town
	}
	inst.BindPersister(f.persist)
	inst.EnterContainer(f.ownerID, f.location, locData, nowMillis())
	f.putLocked(inst)
}

// AddCreated creates count units of templateID per Container.AddCreated,
// joining a stack visible at town or else starting one tagged with it. nextID
// is asked for an id only for a new instance.
func (f *Freight) AddCreated(town int, templateID int32, count int, nextID func() (int32, error)) (*item.Instance, error) {
	tmpl, ok := f.templates.Get(templateID)
	if !ok || nextID == nil {
		return nil, nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if tmpl.Stackable {
		if held := f.itemByTemplateIDLocked(town, templateID); held != nil {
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
	f.enterLocked(town, inst)
	return inst, nil
}

// AddNew creates a new instance of templateID and adds it, tagging it with
// town so it's scoped like every other town-tagged freight item.
func (f *Freight) AddNew(town int, templateID int32, count int, objectID int32) *item.Instance {
	inst, ok := newInstance(f.Templates(), templateID, count, objectID)
	if !ok {
		return nil
	}
	result, _ := f.Add(town, inst)
	return result
}

// ValidateCapacity is Container.ValidateCapacity counting only what is
// visible at town.
func (f *Freight) ValidateCapacity(town, slotCount int) bool {
	if f.limit == nil {
		return true
	}
	return slotsFit(f.VisibleSize(town), slotCount, f.limit(), true)
}
