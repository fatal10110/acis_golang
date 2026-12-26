package itemcontainer

import (
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/fatal10110/acis_golang/shared/model/item"
)

// errNoObjectID is AddCreated's refusal of a zero object id: an instance
// needs a world id to be held.
var errNoObjectID = errors.New("itemcontainer: zero object id")

// orderedItem is an instance paired with its ordering key, copied out once
// so the comparison never re-reads live state.
type orderedItem struct {
	inst *item.Instance
	time int64
}

func keyed(inst *item.Instance) orderedItem {
	return orderedItem{inst: inst, time: inst.TimeValue()}
}

// byContainerOrder is the total order every container lists its contents in:
// descending entry time, then descending object id. That puts the most
// recently acquired item first, which is the order the client expects an
// item list in.
func byContainerOrder(a, b orderedItem) int {
	if d := cmpDesc(a.time, b.time); d != 0 {
		return d
	}
	return cmpDesc(int64(a.inst.ObjectID), int64(b.inst.ObjectID))
}

// sortContainerOrder puts items in byContainerOrder, reading each entry time
// exactly once and sorting the copies. Comparing against live state instead
// would make the sort depend on no writer touching Time until it finished:
// slices.SortFunc does not fault on a key that moves mid-sort, it just
// returns a wrong order, which leaves as a silently wrong ItemList. Copying
// the key also keeps Items() to one instance RLock per item rather than one
// per comparison.
func sortContainerOrder(items []*item.Instance) {
	order := make([]orderedItem, len(items))
	for i, inst := range items {
		order[i] = keyed(inst)
	}
	slices.SortFunc(order, byContainerOrder)
	for i, o := range order {
		items[i] = o.inst
	}
}

func cmpDesc(a, b int64) int {
	switch {
	case a > b:
		return -1
	case a < b:
		return 1
	default:
		return 0
	}
}

// Container is one owned collection of item instances sitting at a single
// item.Location: a private warehouse, a clan warehouse, or freight. An
// equip-capable collection (a player or pet's own inventory) is an
// Inventory, which wraps a Container and adds paperdoll slots.
//
// A warehouse or freight takes the source of its slot limit at construction
// (see ValidateCapacity); this package doesn't load config or read owner
// stats itself. An inventory takes its limits from its owner instead
// (Inventory.SetLimiter).
//
// mu guards the membership map and its template index. Mutable item fields
// are guarded by item.Instance once an instance is visible outside
// construction/restore code.
type Container struct {
	ownerID   int32
	location  item.Location
	templates *item.Table
	// limit reports how many item stacks/instances the container may hold
	// right now, nil for no limit. It is set once at construction.
	limit func() int
	// now stamps the items entering the container (nowMillis). It is set
	// once, before the container is shared.
	now func() time.Time

	mu    sync.RWMutex
	items map[int32]*item.Instance
	// byTemplate indexes items by template id, so template lookups touch
	// only that template's instances. A bucket is unordered: readers order
	// it themselves, since entry times move after insertion. Only
	// membership writes touch it (a template id never changes), and every
	// one goes through putLocked, dropLocked or clearLocked.
	byTemplate map[int32][]*item.Instance
	persist    item.Persister
}

// NewContainer returns an empty container owned by ownerID, holding items
// at location, resolving templates against templates. Its items' entry times
// are the wall clock's unless SetEntryClock gives another.
func NewContainer(ownerID int32, location item.Location, templates *item.Table) *Container {
	return &Container{
		ownerID:    ownerID,
		location:   location,
		templates:  templates,
		now:        time.Now,
		items:      make(map[int32]*item.Instance),
		byTemplate: make(map[int32][]*item.Instance),
	}
}

// SetEntryClock stamps the items entering the container from now on with
// now's time. Call it before the container is shared.
func (c *Container) SetEntryClock(now func() time.Time) { c.now = now }

// nowMillis stamps an item as it enters the container. Containers order
// their contents newest-first, so this is the ordering key, not just
// bookkeeping. It is persisted with the item.
func (c *Container) nowMillis() int64 { return c.now().UnixMilli() }

// putLocked makes inst the instance held under its object id. The caller
// holds c.mu for writing.
func (c *Container) putLocked(inst *item.Instance) {
	if old, ok := c.items[inst.ObjectID]; ok {
		if old == inst {
			return
		}
		c.unindexLocked(old)
	}
	c.items[inst.ObjectID] = inst
	c.byTemplate[inst.TemplateID] = append(c.byTemplate[inst.TemplateID], inst)
}

// dropLocked removes the instance held under objectID, if any. The caller
// holds c.mu for writing.
func (c *Container) dropLocked(objectID int32) {
	inst, ok := c.items[objectID]
	if !ok {
		return
	}
	delete(c.items, objectID)
	c.unindexLocked(inst)
}

func (c *Container) unindexLocked(inst *item.Instance) {
	bucket := c.byTemplate[inst.TemplateID]
	i := slices.Index(bucket, inst)
	if i < 0 {
		return
	}
	last := len(bucket) - 1
	bucket[i] = bucket[last]
	bucket[last] = nil
	if last == 0 {
		delete(c.byTemplate, inst.TemplateID)
		return
	}
	c.byTemplate[inst.TemplateID] = bucket[:last]
}

// clearLocked empties the container. The caller holds c.mu for writing.
func (c *Container) clearLocked() {
	clear(c.items)
	clear(c.byTemplate)
}

// NewContainerWithPersister returns an empty container whose items persist
// through persist. limit reports how many item stacks/instances it may hold
// and is asked each time ValidateCapacity judges; nil is no limit.
func NewContainerWithPersister(ownerID int32, location item.Location, templates *item.Table, persist item.Persister, limit func() int) *Container {
	c := NewContainer(ownerID, location, templates)
	c.persist = persist
	c.limit = limit
	return c
}

// OwnerID returns the owning actor's object id.
func (c *Container) OwnerID() int32 { return c.ownerID }

// Location returns the item.Location this container's own items sit at.
func (c *Container) Location() item.Location { return c.location }

// Templates returns the template table this container resolves item ids
// against.
func (c *Container) Templates() *item.Table { return c.templates }

// ReleasePersistence ends the container's persistence dependency when its
// owner is torn down: the items it still holds stop scheduling writes and a
// later Add binds nothing. Items that already left keep the persister they
// carry, so a transfer out never loses coverage; work already queued stays
// flushable.
func (c *Container) ReleasePersistence() {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.persist
	c.persist = nil
	for _, inst := range c.items {
		inst.ReleasePersister(p)
	}
}

// Size returns the number of item instances the container holds.
func (c *Container) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// Items returns every item instance the container holds in
// byContainerOrder: newest entry first, object id descending within a tie.
// Packets built straight from this slice (ItemList, TradeStart,
// PackageSendableList) inherit that order, which is the whole point of it.
func (c *Container) Items() []*item.Instance {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.itemsLocked()
}

func (c *Container) itemsLocked() []*item.Instance {
	out := make([]*item.Instance, 0, len(c.items))
	for _, inst := range c.items {
		out = append(out, inst)
	}
	sortContainerOrder(out)
	return out
}

// HasItem reports whether the container holds any instance of templateID.
// Quest conditions ask it per template id on every hit, so it answers from
// the template index without looking at any instance.
func (c *Container) HasItem(templateID int32) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.byTemplate[templateID]) > 0
}

// HasItems reports whether the container holds at least one instance of
// every id in templateIDs.
func (c *Container) HasItems(templateIDs ...int32) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, id := range templateIDs {
		if len(c.byTemplate[id]) == 0 {
			return false
		}
	}
	return true
}

// HasAnyItem reports whether the container holds at least one instance of
// any id in templateIDs.
func (c *Container) HasAnyItem(templateIDs ...int32) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, id := range templateIDs {
		if len(c.byTemplate[id]) > 0 {
			return true
		}
	}
	return false
}

// ItemsByTemplateID returns every instance of templateID the container
// holds, in byContainerOrder.
func (c *Container) ItemsByTemplateID(templateID int32) []*item.Instance {
	c.mu.RLock()
	defer c.mu.RUnlock()
	bucket := c.byTemplate[templateID]
	if len(bucket) == 0 {
		return nil
	}
	out := slices.Clone(bucket)
	sortContainerOrder(out)
	return out
}

// ItemByTemplateID returns the first instance of templateID the container
// holds, or nil if it holds none.
func (c *Container) ItemByTemplateID(templateID int32) *item.Instance {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.itemByTemplateIDLocked(templateID)
}

// itemByTemplateIDLocked returns the first matching instance in
// byContainerOrder. "First" has to mean the same thing it does in Items(),
// or destroying "the" instance of a template would pick an arbitrary one of
// several — a different enchant level than the player watched disappear.
// It scans for the ordering-best candidate rather than sorting, so callers
// that only want one instance don't pay for a slice and a sort.
func (c *Container) itemByTemplateIDLocked(templateID int32) *item.Instance {
	var best orderedItem
	for _, inst := range c.byTemplate[templateID] {
		if cand := keyed(inst); best.inst == nil || byContainerOrder(cand, best) < 0 {
			best = cand
		}
	}
	return best.inst
}

// ItemByObjectID returns the instance identified by objectID, or nil if the
// container doesn't hold it.
func (c *Container) ItemByObjectID(objectID int32) *item.Instance {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.items[objectID]
}

// ItemCount reports how many units of templateID the container holds.
// enchantLevel restricts the match to that exact enchant level, or matches
// any level when negative. includeEquipped controls whether an equipped
// instance counts. A stackable match returns that single stack's count
// directly (the container invariant is that at most one stack of a given
// template/enchant combination ever coexists); a non-stackable match
// accumulates one per matching instance.
func (c *Container) ItemCount(templateID int32, enchantLevel int, includeEquipped bool) int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	count := 0
	for _, inst := range c.byTemplate[templateID] {
		st := inst.Snapshot()
		if enchantLevel >= 0 && st.EnchantLevel != enchantLevel {
			continue
		}
		if !includeEquipped && st.Equipped() {
			continue
		}
		tmpl, _ := c.templates.Get(inst.TemplateID)
		if tmpl != nil && tmpl.Stackable {
			return st.Count
		}
		count++
	}
	return count
}

// Adena returns the container's adena count.
func (c *Container) Adena() int {
	return c.ItemCount(item.AdenaID, -1, true)
}

// Add adds inst to the container, merging into an existing stack of the
// same template when one already exists and the template is stackable.
// When merged, inst's own identity is absorbed into the pre-existing
// stack: absorbed is true, inst's own state is reset as destroyed — so a
// row it may have had is deleted rather than surviving alongside the units
// now counted on the pre-existing stack — and its object id is no longer
// live. Object ids are not reused within a session, so that id is never
// handed out again. The returned instance is always the one the container
// now actually holds.
func (c *Container) Add(inst *item.Instance) (result *item.Instance, absorbed bool) {
	if inst == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	tmpl, _ := c.templates.Get(inst.TemplateID)
	if old := c.itemByTemplateIDLocked(inst.TemplateID); old != nil && tmpl != nil && tmpl.Stackable {
		old.AddCount(inst.Snapshot().Count)
		inst.DestroyState()
		return old, true
	}
	if inst.ObjectID == 0 {
		return nil, false
	}

	c.insertLocked(inst)
	return inst, false
}

// insertLocked makes inst one of c's items. The caller holds c.mu.
func (c *Container) insertLocked(inst *item.Instance) {
	// Hand the item this container's persister before the move itself
	// mutates it, so the ownership/location change that brings it in is the
	// first thing reported. A container with no persister of its own leaves
	// the one the item already carries in place: moving between containers
	// never unregisters an item.
	inst.BindPersister(c.persist)
	inst.EnterContainer(c.ownerID, c.location, 0, c.nowMillis())
	c.putLocked(inst)
}

// AddNew creates a new instance of templateID, using objectID as its
// pre-allocated world id, and adds it to the container the same way Add
// does. count is clamped to at least 1. It returns nil when templateID
// isn't a loaded template.
//
// It always creates exactly one instance: a stackable template gets count
// units on it, a non-stackable one gets a single unit regardless of count.
// When the units join a stack the container already holds, objectID is not
// used: the returned instance carries another id, and objectID stays spent,
// since object ids are not reused within a session. It serves callers
// holding an id already assigned; a new item takes AddCreated, which takes
// an id only when one is needed.
func (c *Container) AddNew(templateID int32, count int, objectID int32) *item.Instance {
	inst, ok := newInstance(c.templates, templateID, count, objectID)
	if !ok {
		return nil
	}
	result, _ := c.Add(inst)
	return result
}

// AddCreated creates count units of templateID the way AddNew does, but
// takes the new instance's object id from nextID only when an instance is
// created: units of a stackable template the container already holds join
// that stack and take no id. It returns nil and no error when templateID
// isn't a loaded template, and nil with nextID's error when no id could be
// taken.
func (c *Container) AddCreated(templateID int32, count int, nextID func() (int32, error)) (*item.Instance, error) {
	result, _, err := c.addCreated(templateID, count, nextID)
	return result, err
}

// addCreated is AddCreated, also reporting whether the units joined a held
// stack. The held-stack check and the insert share one critical section, so
// an id is taken exactly when a new instance goes in.
func (c *Container) addCreated(templateID int32, count int, nextID func() (int32, error)) (result *item.Instance, joined bool, err error) {
	tmpl, ok := c.templates.Get(templateID)
	if !ok || nextID == nil {
		return nil, false, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if tmpl.Stackable {
		if held := c.itemByTemplateIDLocked(templateID); held != nil {
			held.AddCount(max(count, 1))
			return held, true, nil
		}
	}
	id, err := nextID()
	if err != nil {
		return nil, false, err
	}
	if id == 0 {
		return nil, false, errNoObjectID
	}
	inst := buildInstance(tmpl, count, id)
	c.insertLocked(inst)
	return inst, false, nil
}

func newInstance(templates *item.Table, templateID int32, count int, objectID int32) (*item.Instance, bool) {
	tmpl, ok := templates.Get(templateID)
	if !ok {
		return nil, false
	}
	return buildInstance(tmpl, count, objectID), true
}

// buildInstance is a fresh instance of tmpl under objectID: count units,
// at least one, and exactly one for a template that does not stack.
func buildInstance(tmpl *item.Template, count int, objectID int32) *item.Instance {
	if count < 1 || !tmpl.Stackable {
		count = 1
	}
	return &item.Instance{
		ObjectID:   objectID,
		TemplateID: tmpl.ID,
		Count:      count,
		ManaLeft:   tmpl.InitialManaLeft(),
	}
}

// Remove removes inst from the container, leaving its ownership and
// location fields untouched — a plain container never resets them itself
// (Inventory does, but only after it has also cleared any paperdoll slot
// inst occupied; see Inventory.Remove). It reports whether inst was
// actually held.
func (c *Container) Remove(inst *item.Instance) bool {
	c.mu.Lock()
	_, ok := c.items[inst.ObjectID]
	if ok {
		c.dropLocked(inst.ObjectID)
	}
	c.mu.Unlock()
	return ok
}

// DestroyItem destroys count units of inst: when inst holds more than
// count, its count is simply reduced and inst is returned; when it holds
// exactly count, inst is removed from the container, its state reset (as
// if destroyed), and returned; when it holds fewer than count, nothing
// changes and nil is returned.
//
// The caller remains responsible for releasing inst's object id and
// removing it from the world registry once this returns inst with a
// now-zero count.
func (c *Container) DestroyItem(inst *item.Instance, count int) *item.Instance {
	if inst == nil || count <= 0 {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.items[inst.ObjectID] != inst {
		return nil
	}
	return destroyItemCore(inst, count, func(inst *item.Instance) bool {
		c.dropLocked(inst.ObjectID)
		return true
	}, nil)
}

func destroyItemCore(inst *item.Instance, count int, remove func(*item.Instance) bool, modified func(*item.Instance)) *item.Instance {
	held := inst.CountValue()
	if held > count {
		if _, ok := inst.ReduceCount(count); !ok {
			return nil
		}
		if modified != nil {
			modified(inst)
		}
		return inst
	}
	if held < count {
		return nil
	}
	if !remove(inst) {
		return nil
	}
	inst.DestroyState()
	return inst
}

// DestroyByObjectID destroys count units of the instance identified by
// objectID, per DestroyItem.
func (c *Container) DestroyByObjectID(objectID int32, count int) *item.Instance {
	return c.DestroyItem(c.ItemByObjectID(objectID), count)
}

// DestroyByTemplateID destroys count units of the first instance of
// templateID found, per DestroyItem.
func (c *Container) DestroyByTemplateID(templateID int32, count int) *item.Instance {
	return c.DestroyItem(c.ItemByTemplateID(templateID), count)
}

// DestroyAll destroys every unit of inst.
func (c *Container) DestroyAll(inst *item.Instance) *item.Instance {
	if inst == nil {
		return nil
	}
	return c.DestroyItem(inst, inst.CountValue())
}

// DestroyAllItems destroys every item instance the container holds.
func (c *Container) DestroyAllItems() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, inst := range c.items {
		inst.DestroyState()
	}
	c.clearLocked()
}

// Receiver is a container a transfer moves items into: a whole instance
// arrives through Add, split-off units through AddCreated, and a stackable
// item merges into the stack ItemByTemplateID names. A freight is a
// Receiver only as used from a town (Freight.At), which answers all three by
// that town.
type Receiver interface {
	Add(inst *item.Instance) (result *item.Instance, absorbed bool)
	AddCreated(templateID int32, count int, nextID func() (int32, error)) (*item.Instance, error)
	ItemByTemplateID(templateID int32) *item.Instance
}

// noObjectID is the nextID of a transfer given none: a move that needs a new
// instance in its target fails instead of creating one under id 0.
func noObjectID() (int32, error) { return 0, errNoObjectID }

// Transfer moves count units of the instance identified by objectID from
// c into target, merging into an existing stack in target when the item
// is stackable and target already holds one. nextID is asked for an object
// id only when target must take a new instance (a partial-count transfer
// of a stackable item into a target that holds none), so units joining a
// held stack take none; a nil nextID refuses that case. It returns the
// resulting instance in target (nil if objectID isn't held by c, or with
// nextID's error when the units left c but no id could be taken for
// them), and reports via freed/freedObjectID an object id no longer live —
// either objectID itself (fully absorbed into an existing target stack or
// fully destroyed here) or none. Object ids are not reused within a
// session, so a freed id is never handed out again.
//
// The caller remains responsible for undoing any life-stone augmentation
// bonus a transferred instance was granting its previous owner — that's
// stat-engine behavior this package doesn't own.
func (c *Container) Transfer(objectID int32, count int, target Receiver, nextID func() (int32, error)) (result *item.Instance, freedObjectID int32, freed bool, err error) {
	if target == nil || count <= 0 {
		return nil, 0, false, nil
	}
	if nextID == nil {
		nextID = noObjectID
	}

	c.mu.Lock()
	src := c.items[objectID]
	if src == nil {
		c.mu.Unlock()
		return nil, 0, false, nil
	}
	st := src.Snapshot()
	templateID := st.TemplateID
	tmpl, _ := c.templates.Get(templateID)
	stackable := tmpl != nil && tmpl.Stackable
	if count > st.Count {
		count = st.Count
	}
	sourceCount := st.Count
	c.mu.Unlock()

	var targetItem *item.Instance
	if stackable {
		targetItem = target.ItemByTemplateID(templateID)
	}

	c.mu.Lock()
	src = c.items[objectID]
	if src == nil {
		c.mu.Unlock()
		return nil, 0, false, nil
	}
	st = src.Snapshot()
	if st.TemplateID != templateID || st.Count != sourceCount {
		c.mu.Unlock()
		return nil, 0, false, nil
	}
	if count > st.Count {
		count = st.Count
	}
	if st.Count == count && targetItem == nil {
		c.dropLocked(objectID)
		c.mu.Unlock()
		// A stack target gained since the check absorbs src, whose id is
		// then free.
		result, absorbed := target.Add(src)
		if absorbed {
			return result, objectID, true, nil
		}
		return result, 0, false, nil
	}

	if st.Count > count {
		if _, ok := src.ReduceCount(count); !ok {
			c.mu.Unlock()
			return nil, 0, false, nil
		}
	} else {
		c.dropLocked(objectID)
		src.DestroyState()
		freedObjectID, freed = objectID, true
	}
	c.mu.Unlock()

	// The units join target's stack when it still holds one, and only a new
	// instance takes an id.
	result, err = target.AddCreated(templateID, count, nextID)
	return result, freedObjectID, freed, err
}

// Restore replaces c's contents with persisted item rows at c's location,
// without changing their state beyond the owner and entry time. A
// stackable row of a template c already holds merges into that stack, as
// a restore merges them: the grown stack and the absorbed row's delete are
// both scheduled. Every other row is restored as read and schedules no
// write.
func (c *Container) Restore(items []*item.Instance) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clearLocked()
	restoredAt := c.nowMillis()
	for _, inst := range items {
		if inst == nil {
			continue
		}
		st := inst.Snapshot()
		if st.Location != c.location {
			continue
		}
		inst.EnterContainer(c.ownerID, st.Location, st.LocationData, restoredAt)
		if tmpl, _ := c.templates.Get(inst.TemplateID); tmpl != nil && tmpl.Stackable {
			// A freight restore merges across town tags too: its rows are
			// read with no town selected.
			if held := c.itemByTemplateIDLocked(inst.TemplateID); held != nil {
				held.BindPersister(c.persist)
				inst.BindPersister(c.persist)
				held.AddCount(st.Count)
				inst.DestroyState()
				continue
			}
		}
		c.putLocked(inst)
	}
	for _, inst := range c.items {
		inst.BindPersister(c.persist)
	}
}

// ValidateCapacity reports whether adding slotCount more stacks/instances
// keeps the container within its limit as it is now. Adding nothing always
// fits, and so does anything in a container with no limit; a limit of 0
// admits nothing.
//
// The limit is read with no container lock held: the owner's may read the
// paperdoll.
func (c *Container) ValidateCapacity(slotCount int) bool {
	if c.limit == nil {
		return true
	}
	return slotsFit(c.Size(), slotCount, c.limit(), true)
}

// slotsFit reports whether slotCount more stacks fit beside size held ones
// under limit; an unbounded container, or adding nothing, always fits.
func slotsFit(size, slotCount, limit int, bounded bool) bool {
	return slotCount == 0 || !bounded || size+slotCount <= limit
}
