package inventory

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// Store is a warehouse, or a freight used from one town, that items move into
// and out of.
type Store interface {
	itemcontainer.Receiver
	OwnerID() int32
	// ValidateCapacity reports whether slotCount more stacks fit under the
	// store's limit as it is now.
	ValidateCapacity(slotCount int) bool
	ItemByObjectID(objectID int32) *item.Instance
	Transfer(objectID int32, count int, target itemcontainer.Receiver, nextID func() (int32, error)) (result *item.Instance, freedObjectID int32, freed bool, err error)
}

// DepositableItems lists the items of inv a warehouse deposit window offers,
// in inventory order: every available item, non-tradable ones only for a
// private warehouse, that the warehouse accepts.
func (s *Service) DepositableItems(inv *itemcontainer.Inventory, h Holder, private bool) []*item.Instance {
	if inv == nil {
		return nil
	}
	var out []*item.Instance
	for _, inst := range inv.Items() {
		tmpl, ok := inv.Templates().Get(inst.TemplateID)
		if ok && h.available(inst, tmpl, private) && inst.Depositable(tmpl, private) {
			out = append(out, inst)
		}
	}
	return out
}

// SendableItems lists the items of inv a package can carry, in inventory
// order: every available tradable item.
func (s *Service) SendableItems(inv *itemcontainer.Inventory, h Holder) []*item.Instance {
	if inv == nil {
		return nil
	}
	var out []*item.Instance
	for _, inst := range inv.Items() {
		tmpl, ok := inv.Templates().Get(inst.TemplateID)
		if ok && h.available(inst, tmpl, false) {
			out = append(out, inst)
		}
	}
	return out
}

// StoreOutcome is how a warehouse or freight transfer ended.
type StoreOutcome int

const (
	// StoreDropped refused the request with no answer, or stopped it part
	// way through the moves with no answer.
	StoreDropped StoreOutcome = iota
	// StoreOverCapacity would overfill the receiving warehouse or freight.
	StoreOverCapacity
	// StoreNotEnoughAdena could not pay the fee.
	StoreNotEnoughAdena
	// StoreSlotsFull would overfill the receiving inventory.
	StoreSlotsFull
	// StoreWeightExceeded would overload the receiving inventory.
	StoreWeightExceeded
	// StoreDone ran every move.
	StoreDone
	// StoreNotAuthorized refused the request because the holder's access
	// level forbids moving items through a shared store; nothing moved.
	StoreNotAuthorized
)

// MayUseStore reports whether a holder under rights may move items through
// a store: a private warehouse is open to every access level, a shared one
// (a clan warehouse or a freight) needs the transaction right.
func MayUseStore(rights admin.AccessLevel, private bool) bool {
	return private || rights.AllowTransaction
}

// MayReachFreight reports whether a holder under rights may send a package:
// one standing at a warehouse keeper may, and a game master may from
// anywhere.
func MayReachFreight(rights admin.AccessLevel, atKeeper bool) bool {
	return atKeeper || rights.IsGM
}

// Deposit moves rows from inv into store for fee adena: a private
// warehouse when private, otherwise a public one (freight). Every row must
// name an item the holder may let go of, or nothing happens. The fee is taken
// once the slots the rows need fit in store, and only then are the items
// moved: a row the warehouse does not accept is skipped, its fee kept, and a
// row no longer held as checked stops the moves there. Rows that would push a
// stack of store past the largest int32 drop the whole request, nothing moved
// or paid.
//
// The adena left after the rows is counted in 32 bits and wraps on
// overflow. rights is the holder's access level, checked first.
func (s *Service) Deposit(inv *itemcontainer.Inventory, store Store, rows []Move, h Holder, private bool, fee int, rights admin.AccessLevel) (Result, StoreOutcome, error) {
	if !MayUseStore(rights, private) {
		return Result{}, StoreNotAuthorized, nil
	}
	if inv == nil || store == nil {
		return Result{}, StoreDropped, nil
	}
	adena := int32(inv.Adena())
	slots := 0
	arriving := itemcontainer.Incoming{}
	for _, row := range rows {
		inst, tmpl := s.heldItem(inv, row, h)
		if inst == nil {
			return Result{}, StoreDropped, nil
		}
		slots += itemcontainer.SlotsTaken(store, inst.TemplateID, tmpl.Stackable, row.Count)
		if inst.TemplateID == item.AdenaID {
			adena -= int32(row.Count)
		}
		if tmpl.Stackable && inst.Depositable(tmpl, private) && h.available(inst, tmpl, private) {
			arriving.Add(inst.TemplateID, row.Count)
		}
	}
	if !store.ValidateCapacity(slots) {
		return Result{}, StoreOverCapacity, nil
	}
	if int64(adena) < int64(fee) {
		return Result{}, StoreNotEnoughAdena, nil
	}
	if !arriving.Fits(store) {
		return Result{}, StoreDropped, nil
	}
	if !payAdena(inv, fee) {
		return Result{}, StoreNotEnoughAdena, nil
	}
	var res Result
	for _, row := range rows {
		inst, tmpl := s.heldItem(inv, row, h)
		if inst == nil {
			return res, StoreDropped, nil
		}
		if !inst.Depositable(tmpl, private) || !h.available(inst, tmpl, private) {
			continue
		}
		if err := s.storeMove(&res, inv, store, inst, tmpl, row.Count); err != nil {
			return res, StoreDone, err
		}
	}
	return res, StoreDone, nil
}

// SendPackage sends rows from inv to the freight store of another of the
// holder's characters for fee adena. A row naming an item the holder may
// not let go of is left out, its fee still charged; a row naming a
// non-tradable or quest item refuses the whole package, as does one needing
// more slots than store has left. A hero item is never sent,
// its fee kept, and a worn item is taken off first. atKeeper reports that
// the holder stands at a warehouse keeper and rights is its access level,
// checked first: a holder out of a keeper's reach is dropped (see
// MayReachFreight), then one without the transaction right is refused, a
// freight being a shared store. Rows that would push a stack of store past
// the largest int32 drop the whole package, nothing moved or paid.
func (s *Service) SendPackage(inv *itemcontainer.Inventory, store Store, rows []Move, h Holder, fee int, atKeeper bool, rights admin.AccessLevel) (Result, StoreOutcome, error) {
	if !MayReachFreight(rights, atKeeper) {
		return Result{}, StoreDropped, nil
	}
	if !MayUseStore(rights, false) {
		return Result{}, StoreNotAuthorized, nil
	}
	if inv == nil || store == nil {
		return Result{}, StoreDropped, nil
	}
	adena := int32(inv.Adena())
	slots := 0
	valid := make([]bool, len(rows))
	arriving := itemcontainer.Incoming{}
	for i, row := range rows {
		inst, tmpl := s.heldItem(inv, row, h)
		if inst == nil {
			continue
		}
		if !inst.Tradable(tmpl) || inst.QuestItem(tmpl) {
			return Result{}, StoreDropped, nil
		}
		valid[i] = true
		if inst.TemplateID == item.AdenaID {
			adena -= int32(row.Count)
		}
		slots += itemcontainer.SlotsTaken(store, inst.TemplateID, tmpl.Stackable, row.Count)
		if tmpl.Stackable {
			arriving.Add(inst.TemplateID, row.Count)
		}
	}
	if !store.ValidateCapacity(slots) {
		return Result{}, StoreOverCapacity, nil
	}
	if int64(adena) < int64(fee) {
		return Result{}, StoreNotEnoughAdena, nil
	}
	if !arriving.Fits(store) {
		return Result{}, StoreDropped, nil
	}
	if !payAdena(inv, fee) {
		return Result{}, StoreNotEnoughAdena, nil
	}
	var res Result
	for i, row := range rows {
		if !valid[i] {
			continue
		}
		inst := inv.ItemByObjectID(row.ObjectID)
		if inst == nil {
			continue
		}
		tmpl, ok := inv.Templates().Get(inst.TemplateID)
		if !ok || tmpl.HeroItem() {
			continue
		}
		st := inst.Snapshot()
		if st.Equipped() && row.Count >= st.Count {
			changed := inv.UnequipItem(inst)
			res.Changed = append(res.Changed, changed...)
			res.EquipmentChanged = res.EquipmentChanged || len(changed) > 0
		}
		if err := s.storeMove(&res, inv, store, inst, tmpl, row.Count); err != nil {
			return res, StoreDone, err
		}
	}
	return res, StoreDone, nil
}

// Withdraw moves rows from store into inv. Every row must name an item
// store holds at least the row's count of, or nothing happens; the rows
// must fit in inv's free slots and weight limit. A row store no longer
// holds as checked is skipped. Rows that would push a stack of inv past the
// largest int32 drop the whole request, nothing moved.
//
// The weight is summed in 32 bits and wraps on overflow. store is a
// private warehouse when private; rights is the holder's access level,
// checked first.
func (s *Service) Withdraw(store Store, inv *itemcontainer.Inventory, rows []Move, private bool, rights admin.AccessLevel) (Result, StoreOutcome, error) {
	if !MayUseStore(rights, private) {
		return Result{}, StoreNotAuthorized, nil
	}
	if inv == nil || store == nil {
		return Result{}, StoreDropped, nil
	}
	var weight int32
	slots := 0
	arriving := itemcontainer.Incoming{}
	for _, row := range rows {
		inst := store.ItemByObjectID(row.ObjectID)
		if inst == nil || inst.CountValue() < row.Count {
			return Result{}, StoreDropped, nil
		}
		tmpl, ok := inv.Templates().Get(inst.TemplateID)
		if !ok {
			return Result{}, StoreDropped, nil
		}
		weight += int32(row.Count) * tmpl.Weight
		slots += itemcontainer.SlotsTaken(inv, inst.TemplateID, tmpl.Stackable, row.Count)
		if tmpl.Stackable && row.Count > 0 {
			arriving.Add(inst.TemplateID, row.Count)
		}
	}
	if !inv.ValidateCapacity(slots) {
		return Result{}, StoreSlotsFull, nil
	}
	if !inv.ValidateWeight(int(weight)) {
		return Result{}, StoreWeightExceeded, nil
	}
	if !arriving.Fits(inv) {
		return Result{}, StoreDropped, nil
	}
	var res Result
	for _, row := range rows {
		inst := store.ItemByObjectID(row.ObjectID)
		// A row of no units moves nothing.
		if inst == nil || inst.CountValue() < row.Count || row.Count < 1 {
			continue
		}
		tmpl, ok := inv.Templates().Get(inst.TemplateID)
		if !ok {
			continue
		}
		var target *item.Instance
		if tmpl.Stackable {
			target = inv.ItemByTemplateID(inst.TemplateID)
		}
		if err := s.move(&res, store.OwnerID(), inst, row.Count, target, func(nextID func() (int32, error)) (*item.Instance, int32, bool, error) {
			return store.Transfer(row.ObjectID, row.Count, inv, nextID)
		}); err != nil {
			return res, StoreDone, err
		}
	}
	return res, StoreDone, nil
}

// heldItem returns the item of inv a deposit row names, with its template,
// when the holder may let row.Count of it go.
func (s *Service) heldItem(inv *itemcontainer.Inventory, row Move, h Holder) (*item.Instance, *item.Template) {
	inst := inv.ItemByObjectID(row.ObjectID)
	if inst == nil {
		return nil, nil
	}
	tmpl, ok := inv.Templates().Get(inst.TemplateID)
	if !ok || !h.Releases(inst.Snapshot(), tmpl.Stackable, row.Count) {
		return nil, nil
	}
	return inst, tmpl
}

// storeMove moves count units of inst from inv into store.
func (s *Service) storeMove(res *Result, inv *itemcontainer.Inventory, store Store, inst *item.Instance, tmpl *item.Template, count int) error {
	var target *item.Instance
	if tmpl.Stackable {
		target = store.ItemByTemplateID(inst.TemplateID)
	}
	return s.move(res, inv.OwnerID(), inst, count, target, func(nextID func() (int32, error)) (*item.Instance, int32, bool, error) {
		return inv.TransferItem(inst.ObjectID, count, store, nextID)
	})
}

// move runs transfer, which moves count units of inst out of the container
// sourceOwnerID owns, and records the rows it changed. target is the stack
// the units merge into, or nil. Only a move that splits inst into a
// receiver holding no stack of it takes a new object id up front; one that
// lands on target takes none.
func (s *Service) move(res *Result, sourceOwnerID int32, inst *item.Instance, count int, target *item.Instance, transfer func(nextID func() (int32, error)) (*item.Instance, int32, bool, error)) error {
	id, ok, err := s.reserveMove(inst.CountValue() > count && target == nil)
	if err != nil {
		return err
	}
	if !ok {
		return errNoIDAllocator
	}
	moved, freedID, freed, err := transfer(id.next)
	if moved == nil && err == nil {
		return nil
	}
	if moved != inst && inst.CountValue() > 0 {
		res.Persist = append(res.Persist, Update(inst))
	}
	if freed {
		res.Persist = append(res.Persist, Delete(sourceOwnerID, freedID))
	}
	if moved == nil {
		// The units left the source, but no id could be taken for them.
		return err
	}
	if id.created(moved) {
		res.Persist = append(res.Persist, Save(moved))
	} else {
		res.Persist = append(res.Persist, Update(moved))
	}
	return nil
}

// payAdena takes count adena from inv, per Inventory.PayAdena.
func payAdena(inv *itemcontainer.Inventory, count int) bool {
	_, ok := inv.PayAdena(count)
	return ok
}
