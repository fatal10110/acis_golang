package merchant

import (
	"context"
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/commons"
	"github.com/fatal10110/acis_golang/shared/model/buylist"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// Config holds the server.properties shop settings.
type Config struct {
	// SiegeGuardsPriceRate scales the price of the siege guard tickets
	// (RateSiegeGuardsPrice).
	SiegeGuardsPriceRate float64
	// AllowWear lets a merchant open its try-on window (AllowWear).
	AllowWear bool
	// WearDelay is how long tried-on items stay shown (WearDelay).
	WearDelay time.Duration
	// WearPrice is the adena one tried-on item costs (WearPrice).
	WearPrice int
}

// DefaultConfig is the shipped server.properties shop settings.
func DefaultConfig() Config {
	return Config{SiegeGuardsPriceRate: 1, AllowWear: true, WearDelay: 5 * time.Second, WearPrice: 10}
}

// IDs allocates the object id of each item a purchase creates.
type IDs interface {
	NextID() (int32, error)
}

// Service answers the merchant windows from the buylists and their stock.
// A nil *Service has no buylists.
type Service struct {
	lists atomic.Pointer[buylist.Table]
	stock *Stock
	ids   IDs
	cfg   Config
	// inventory takes the price of a sale and hands its items over.
	inventory *inventory.Service

	// reloadMu keeps one reload's stock and lists swaps together (write
	// lock) and holds a purchase's stock check and its sale on one side of
	// any reload (read lock).
	reloadMu sync.RWMutex
}

// NewService builds a Service over lists and their stock.
func NewService(lists *buylist.Table, stock *Stock, ids IDs, cfg Config) *Service {
	s := &Service{stock: stock, ids: ids, cfg: cfg, inventory: inventory.NewService(ids)}
	s.lists.Store(lists)
	return s
}

// Reload replaces the buylists with lists and rebuilds their stock from
// the saved rows (Stock.Reload). The stock takes the new products before
// the lists are handed out, so a list read from now on is never sold
// against the old stock. A reload waits for the purchases in progress, so
// one that passed its stock check also sells; a purchase starting after the
// reload with a list read before it finds no stock left on a limited
// product the reload changed, and is refused before it pays. When the rows
// cannot be read, the buylists and their stock stay as they were.
func (s *Service) Reload(ctx context.Context, lists *buylist.Table) error {
	s.reloadMu.Lock()
	defer s.reloadMu.Unlock()
	if s.stock != nil {
		if err := s.stock.Reload(ctx, lists); err != nil {
			return err
		}
	}
	s.lists.Store(lists)
	return nil
}

// Config returns the shop settings.
func (s *Service) Config() Config {
	if s == nil {
		return DefaultConfig()
	}
	return s.cfg
}

// List returns buylist id.
func (s *Service) List(id int) (buylist.List, bool) {
	if s == nil {
		return buylist.List{}, false
	}
	lists := s.lists.Load()
	if lists == nil {
		return buylist.List{}, false
	}
	return lists.Find(id)
}

// ListsForNPC returns the buylists npcID sells from, in load order, and
// how many buylists there are in all.
func (s *Service) ListsForNPC(npcID int) (lists []buylist.List, total int) {
	if s == nil {
		return nil, 0
	}
	all := s.lists.Load()
	if all == nil {
		return nil, 0
	}
	return all.ForNPC(npcID), all.Len()
}

// Count returns p's current stock count, 0 for an unlimited product.
func (s *Service) Count(p buylist.Product) int {
	if s == nil || s.stock == nil {
		return 0
	}
	return s.stock.Count(p)
}

// BuyRow is one item and count of a purchase.
type BuyRow struct {
	ItemID int32
	Count  int32
}

// BuyOutcome is how a purchase ended.
type BuyOutcome int

const (
	// BuyDropped refuses the purchase with no answer: a list no NPC sells
	// for a player who is not a GM, an item not on the list, an unpriced
	// item for a player who is not a GM, rows of a limited
	// item adding up to more than its remaining stock, or a total price
	// overflowing the adena range.
	BuyDropped BuyOutcome = iota
	// BuyQuantityExceeded asks for more than one of a non-stackable item.
	BuyQuantityExceeded
	// BuyWeightExceeded would carry the buyer over its weight limit.
	BuyWeightExceeded
	// BuyWeightOverflow has a row whose count times unit weight leaves the
	// int32 range.
	BuyWeightOverflow
	// BuySlotsFull would take more inventory slots than the buyer has free.
	BuySlotsFull
	// BuyNotEnoughAdena costs more adena than the buyer holds.
	BuyNotEnoughAdena
	// BuyPriceOverflow has a row whose count times taxed unit price leaves
	// the int32 range.
	BuyPriceOverflow
	// BuyDone paid for the items and put them in the inventory.
	BuyDone
)

// Purchase is the result of Buy.
type Purchase struct {
	Outcome BuyOutcome
	// Subtotal is the adena paid, tax included.
	Subtotal int64
}

// Buy sells rows of list to the owner of inv at taxRate on top of the list
// prices; gm lets a GM buy from a list no NPC sells and take unpriced
// items. The rows are all checked
// before anything changes: each item must be on the list, a non-stackable
// one bought singly, the rows of a limited one within its remaining count
// together, each row's taxed price and weight within the int32 range, and
// the total within the adena range, the buyer's weight limit, free slots
// and adena. Then the limited items are taken off their stock in one step,
// all or none, so a buyer who reached the last units first leaves the
// other refused before it pays; the adena is taken, the stock
// given back if it cannot be, and every item created. The new items' object
// ids are taken before anything else changes, so a purchase is never
// charged for an item it does not get. A reload never lands between the
// checks and the sale.
func (s *Service) Buy(inv *itemcontainer.Inventory, list buylist.List, rows []BuyRow, taxRate float64, gm bool) (Purchase, error) {
	// A list no NPC sells opens only through a GM's buy command; anyone
	// else naming it is refused, or any client could buy from a GM list by
	// its id (parity exception #4829).
	if list.NPCID <= 0 && !gm {
		return Purchase{}, nil
	}
	s.reloadMu.RLock()
	defer s.reloadMu.RUnlock()
	var subtotal, slots, weight int64
	// newIDs counts the instances the rows create: each non-stackable item,
	// and one stack of each stackable one the buyer does not hold.
	newIDs := 0
	newStacks := map[int32]bool{}
	weightOverflow := false
	var lots []Lot
	lotOf := map[int32]int{}
	for _, row := range rows {
		p, ok := list.FindProduct(row.ItemID)
		if !ok {
			return Purchase{}, nil
		}
		tmpl, ok := inv.Templates().Get(row.ItemID)
		if !ok {
			return Purchase{}, nil
		}
		if !tmpl.Stackable && row.Count > 1 {
			return Purchase{Outcome: BuyQuantityExceeded}, nil
		}
		price := int32(p.Price)
		if p.SiegeGuardTicket() {
			price = commons.TruncInt32Sat(float64(price) * s.cfg.SiegeGuardsPriceRate)
		}
		if price < 0 || (price == 0 && !gm) {
			return Purchase{}, nil
		}
		if p.LimitedStock() {
			i, ok := lotOf[row.ItemID]
			if !ok {
				i = len(lots)
				lotOf[row.ItemID] = i
				lots = append(lots, Lot{Product: p})
			}
			lots[i].Count += int(row.Count)
			if lots[i].Count > s.Count(p) {
				return Purchase{}, nil
			}
		}
		if math.MaxInt32/row.Count < price {
			return Purchase{}, nil
		}
		// The tax applies to the unit price, before the count.
		price = commons.TruncInt32Sat(float64(price) * (1 + taxRate))
		total := int64(row.Count) * int64(price)
		if total > math.MaxInt32 {
			return Purchase{Outcome: BuyPriceOverflow}, nil
		}
		subtotal += total
		if subtotal > math.MaxInt32 {
			return Purchase{}, nil
		}
		if rowWeight := int64(row.Count) * int64(tmpl.Weight); rowWeight > math.MaxInt32 {
			weightOverflow = true
		} else if !weightOverflow {
			weight += rowWeight
		}
		taken := itemcontainer.SlotsTaken(inv, row.ItemID, tmpl.Stackable, int(row.Count))
		slots += int64(taken)
		switch {
		case !tmpl.Stackable:
			newIDs++
		case taken > 0 && !newStacks[row.ItemID]:
			newStacks[row.ItemID] = true
			newIDs++
		}
	}
	if weightOverflow {
		return Purchase{Outcome: BuyWeightOverflow}, nil
	}
	if weight > math.MaxInt32 || weight < 0 || !inv.ValidateWeight(int(weight)) {
		return Purchase{Outcome: BuyWeightExceeded}, nil
	}
	if slots > math.MaxInt32 || slots < 0 || !inv.ValidateCapacity(int(slots)) {
		return Purchase{Outcome: BuySlotsFull}, nil
	}
	if subtotal < 0 || subtotal > int64(inv.Adena()) {
		return Purchase{Outcome: BuyNotEnoughAdena}, nil
	}
	// The new items' ids are taken before the stock and the adena, so that
	// running out of ids refuses the purchase instead of charging for it.
	ids, err := itemcontainer.ReserveIDs(newIDs, s.ids.NextID)
	if err != nil {
		return Purchase{}, err
	}
	if len(lots) > 0 && (s.stock == nil || !s.stock.Take(lots...)) {
		return Purchase{}, nil
	}
	if !s.pay(inv, subtotal) {
		if len(lots) > 0 {
			s.stock.Return(lots...)
		}
		return Purchase{Outcome: BuyNotEnoughAdena}, nil
	}

	var errs []error
	for _, row := range rows {
		if _, err := s.inventory.Give(inv, row.ItemID, int(row.Count), ids.Next); err != nil {
			errs = append(errs, err)
		}
	}
	return Purchase{Outcome: BuyDone, Subtotal: subtotal}, errors.Join(errs...)
}

// TryOnOutcome is how a try-on ended.
type TryOnOutcome int

const (
	// TryOnDropped refuses the try-on with no answer: a merchant out of
	// reach of a player who is not a GM, an item not on the list, or a total
	// price overflowing the adena range.
	TryOnDropped TryOnOutcome = iota
	// TryOnSameSlot names two items for one paperdoll slot.
	TryOnSameSlot
	// TryOnNegativePrice totals a negative price, as a negative WearPrice
	// does: refused as not enough adena without checking the adena.
	TryOnNegativePrice
	// TryOnNotEnoughAdena costs more adena than the player holds.
	TryOnNotEnoughAdena
	// TryOnDone paid for the try-on.
	TryOnDone
)

// TryOn is the result of TryOn.
type TryOn struct {
	Outcome TryOnOutcome
	// Paid is the adena taken.
	Paid int
	// Items holds the item id tried on at each paperdoll position, 0 where
	// none is.
	Items [item.PaperdollSlots]int32
	// Shown reports whether any item went on.
	Shown bool
}

// TryOn charges the owner of inv WearPrice for each item of itemIDs that
// goes on a paperdoll slot, to show those items worn for a while. Every
// item must be on list; one no slot takes is skipped and costs nothing,
// and two taking one slot refuse the try-on. inReach reports that the
// merchant is within the owner's interaction distance; rights is the
// owner's access level, and a game master tries on out of reach too.
func (s *Service) TryOn(inv *itemcontainer.Inventory, list buylist.List, itemIDs []int32, inReach bool, rights admin.AccessLevel) TryOn {
	if !inReach && !rights.IsGM {
		return TryOn{}
	}
	var res TryOn
	var taken [item.PaperdollSlots]bool
	var total int64
	for _, id := range itemIDs {
		if _, ok := list.FindProduct(id); !ok {
			return TryOn{}
		}
		tmpl, ok := inv.Templates().Get(id)
		if !ok {
			continue
		}
		slot, ok := tmpl.Slot.PaperdollIndex()
		if !ok {
			continue
		}
		if taken[slot] {
			return TryOn{Outcome: TryOnSameSlot}
		}
		taken[slot] = true
		res.Items[slot] = id
		res.Shown = true
		total += int64(s.cfg.WearPrice)
		if total > math.MaxInt32 {
			return TryOn{}
		}
	}
	if total < 0 {
		return TryOn{Outcome: TryOnNegativePrice}
	}
	if !s.pay(inv, total) {
		return TryOn{Outcome: TryOnNotEnoughAdena}
	}
	res.Outcome, res.Paid = TryOnDone, int(total)
	return res
}

// pay takes count adena from inv, reporting false when inv holds less.
// Nothing is taken for a count of 0.
func (s *Service) pay(inv *itemcontainer.Inventory, count int64) bool {
	if count > int64(inv.Adena()) {
		return false
	}
	_, ok := s.inventory.Pay(inv, int(count))
	return ok
}
