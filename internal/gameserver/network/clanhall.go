package network

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	invops "github.com/fatal10110/acis_golang/internal/gameserver/inventory"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// showClanHallInterior sends the decorations of hall hallID to a, a player
// entering its grounds, ahead of the compass update the same zone check
// sends. A hall the hall data does not know shows nothing.
func (l *GameClientLink) showClanHallInterior(hallID int32, a zone.Actor) {
	za, ok := a.(*playerZones)
	if !ok {
		return
	}
	deco, ok := l.hallFunctions.Decoration(hallID)
	if !ok {
		return
	}
	za.live.SendFrame(serverpackets.FrameClanHallDecoration(serverpackets.ClanHallDecoration{
		HallID:       deco.HallID,
		RestoreHP:    deco.RestoreHP,
		RestoreMP:    deco.RestoreMP,
		RestoreExp:   deco.RestoreExp,
		Teleport:     deco.Teleport,
		Curtains:     deco.Curtains,
		SupportMagic: deco.SupportMagic,
		Fixtures:     deco.Fixtures,
		CreateItem:   deco.CreateItem,
	}))
}

// ClanHallBank returns the clan hall bank moving adena through l's clan
// warehouses and item persistence.
func ClanHallBank(l *GameClientLink) *clanhall.WarehouseBank {
	return clanhall.NewWarehouseBank(clanHallItems{l: l}, l.log)
}

// clanHallItems is the clan warehouses and item persistence a clan hall
// bank moves adena through.
type clanHallItems struct{ l *GameClientLink }

func (i clanHallItems) Warehouse(clanID int32) (*itemcontainer.Container, error) {
	return i.l.clanWarehouse(clanID)
}

func (i clanHallItems) BeginOperation(ownerID int32) func() {
	return i.l.belongings.itemInstances.BeginOperation(ownerID)
}

func (i clanHallItems) Destroyed(ownerID int32, inst *item.Instance) {
	i.l.applyPersistActions([]invops.Persist{invops.DestroyedOrUpdated(ownerID, inst)})
}

func (i clanHallItems) Land(items ...*item.Instance) clanhall.Landing { return i.l.landItems(items...) }

func (i clanHallItems) NextObjectID() (int32, error) { return i.l.nextObjectID() }

// landItems returns the write that lands the change just made to items now,
// or nil without item persistence. It may run again, and long after: a row
// that has landed since is left alone, and an item that changed hands is
// written as it is by then (task.ItemInstances.LandPending).
func (l *GameClientLink) landItems(items ...*item.Instance) clanhall.Landing {
	instances := l.belongings.itemInstances
	if instances == nil || l.belongings.items == nil {
		return nil
	}
	ids := make([]int32, 0, len(items))
	for _, inst := range items {
		ids = append(ids, inst.ObjectID)
	}
	return func(ctx context.Context) error { return instances.LandPending(ctx, ids...) }
}

// clanHallNotices tells the clans' members in the world what happened to
// their halls.
type clanHallNotices struct{ l *GameClientLink }

// ClanHallNotifier returns the notifier telling the clans' members
// through l.
func ClanHallNotifier(l *GameClientLink) clanhall.Notifier { return clanHallNotices{l: l} }

// HallChanged refreshes the clan header of cl's members.
func (n clanHallNotices) HallChanged(cl *clan.Clan) {
	n.l.broadcastToClan(cl, 0, func() wire.Frame { return framePledgeShowInfoUpdate(cl) })
}

// TellClan sends notice's system message to cl's members.
func (n clanHallNotices) TellClan(cl *clan.Clan, notice clanhall.Notice) {
	var build func() wire.Frame
	switch notice.Kind {
	case clanhall.NoticeAwarded:
		build = func() wire.Frame {
			return serverpackets.FrameSystemMessageString(serverpackets.SystemMessageClanHallAwardedToClanS1, notice.Clan)
		}
	case clanhall.NoticeNotSold:
		build = func() wire.Frame { return serverpackets.FrameSystemMessage(serverpackets.SystemMessageClanHallNotSold) }
	case clanhall.NoticeFeeDue:
		build = func() wire.Frame {
			return serverpackets.FrameSystemMessageNumber(serverpackets.SystemMessageClanHallPaymentDueTomorrowS1, int32(notice.Lease))
		}
	case clanhall.NoticeFeeOverdue:
		build = func() wire.Frame {
			return serverpackets.FrameSystemMessage(serverpackets.SystemMessageClanHallFeeOverdueOwnershipLost)
		}
	default:
		return
	}
	n.l.broadcastToClan(cl, 0, build)
}

// hallOccupants are the players inside the grounds of hall hallID: the
// first clan hall zone the zone data gives that hall.
func (l *GameClientLink) hallOccupants(hallID int32) []zone.Actor {
	if l.zones == nil {
		return nil
	}
	var grounds *zone.ClanHall
	for _, hall := range zone.OfKind[*zone.ClanHall](l.zones) {
		if int32(hall.ResidenceID) == hallID {
			grounds = hall
			break
		}
	}
	if grounds == nil {
		return nil
	}
	var players []zone.Actor
	for _, a := range grounds.Occupants() {
		if _, ok := a.(*playerZones); ok {
			players = append(players, a)
		}
	}
	return players
}
