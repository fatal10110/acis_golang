package playersave

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// Belongings are the containers a player's session held; nil for one it did
// not load.
type Belongings struct {
	Inventory *itemcontainer.Inventory
	Warehouse *itemcontainer.Container
	Freight   *itemcontainer.Freight
	// Deposits holds the freight of the account's other characters, by
	// character id.
	Deposits map[int32]*itemcontainer.Freight
}

// FlushBelongings queues the last write of b's containers, in the order of its
// fields, and returns the ids of the other characters whose lanes received
// one.
func (s *Service) FlushBelongings(b Belongings) []int32 {
	if b.Inventory != nil {
		s.FlushContainer(b.Inventory)
	}
	if b.Warehouse != nil {
		s.FlushContainer(b.Warehouse)
	}
	if b.Freight != nil {
		s.FlushContainer(b.Freight)
	}
	owners := make([]int32, 0, len(b.Deposits))
	for id, f := range b.Deposits {
		s.FlushContainer(f)
		owners = append(owners, id)
	}
	return owners
}

// Container is an inventory, warehouse or freight whose items are written for
// the last time.
type Container interface {
	ReleasePersistence()
	OwnerID() int32
	Items() []*item.Instance
}

// FlushContainer releases c's persistence dependency, so its items stop
// scheduling with the lazy persistence task, and writes their state on the
// owner's persistence lane: a container that goes away drops out
// of the pending set and is saved at once, rather than leaving rows for a
// tick that will never see the container again. The items are read when the
// job runs, so a change made before it — such as a pet save's control item
// enchant — is included.
//
// The items leave the pending set only once the write has actually
// succeeded. UpdateItems writes the whole container as one atomic flush, so
// a deadline expiring partway through leaves none of it written; keeping
// the container pending hands all of it to the next tick, or to the
// shutdown flush, instead of dropping it on the floor. Nothing writes these
// instances after this job, so a failure also abandons the bound rows they
// hold (task.ItemInstances.FlushReleased): every item must already be in c,
// and stay there, when the job runs.
//
// So a pending entry here means "this item's write has not landed yet", not
// "this item left its container" — the entry carries the container's final
// state and the item is still the owner's. The login side reads it that way:
// restoreItemRows (character_flow.go) does not drop a row just for being
// pending, it asks the entry's own state whether the item is still owned and
// restores it from that state when it is. The two sites have to keep
// agreeing about what an entry means; changing the rule here without
// changing it there turns a failed logout write into a missing inventory.
func (s *Service) FlushContainer(c Container) {
	c.ReleasePersistence()
	if s.Items == nil {
		return
	}
	s.Lanes.Enqueue(c.OwnerID(), func() {
		items := c.Items()
		if len(items) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), LeaveTimeout)
		defer cancel()
		if err := s.Items.FlushReleased(ctx, items); err != nil {
			s.Log.Error().Err(err).Int32("owner_id", c.OwnerID()).Msg("save container items")
		}
	})
}
