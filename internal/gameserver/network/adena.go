package network

import (
	invops "github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/model/item"
)

// inventoryService returns the service p's items are taken through, nil when
// p has no link. Service.Take and Service.Pay work on a nil one.
func (p *livePlayer) inventoryService() *invops.Service {
	if p.link == nil {
		return nil
	}
	return p.link.inventory
}

// reduceAdena takes count adena from live with its notices: not enough adena
// when live holds less, else the amount spent. A count of 0 or less takes
// nothing and says nothing.
func reduceAdena(live *livePlayer, count int) bool {
	_, ok := spendAdena(live, count)
	return ok
}

// spendAdena is reduceAdena that also returns the adena stack the count
// came out of, nil when it took nothing.
func spendAdena(live *livePlayer, count int) (*item.Instance, bool) {
	inv := live.Inventory()
	if inv == nil || count > inv.Adena() {
		live.SendFrame(serverpackets.FrameSystemMessage(serverpackets.SystemMessageYouNotEnoughAdena))
		return nil, false
	}
	res, ok := live.inventoryService().Pay(inv, count)
	if res.Item != nil {
		live.SendFrame(serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageS1DisappearedAdena, int32(count)))
	}
	return res.Item, ok
}

// takeAdena takes count adena from inv without a notice, reporting false,
// taking none, when inv holds less. A count of 0 or less takes nothing.
func takeAdena(inv *itemcontainer.Inventory, count int) bool {
	_, ok := inv.PayAdena(count)
	return ok
}
