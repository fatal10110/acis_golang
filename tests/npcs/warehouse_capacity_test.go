package npcs

import (
	"context"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestFreightEmptyCheckUsesTheTownLastOpened pins which town WithdrawF
// counts the freight at before it selects the keeper's own: the one the
// freight was last opened at this session, none at first. With the only item
// waiting across a region edge, the first WithdrawF, beside the near keeper,
// counts it and lists nothing; the next, beside the keeper of the item's own
// region, still counts at the near region and calls the freight empty.
func TestFreightEmptyCheckUsesTheTownLastOpened(t *testing.T) {
	t.Parallel()
	w := bootFreightPrepared(t, func(srv *gameservertest.Server, sender int32, _ *player.Character) {
		moveToRegionEdge(t, srv, sender, 0)
		var x, y int
		if err := srv.DB.QueryRowContext(context.Background(), "SELECT x, y FROM characters WHERE obj_Id = ?", sender).Scan(&x, &y); err != nil {
			t.Fatalf("read position: %v", err)
		}
		if err := srv.Items.Create(context.Background(), sender, item.Instance{
			ObjectID: srv.NewObjectID(), TemplateID: swordID, OwnerID: sender, Count: 1, Time: 1000,
			Location: item.LocationFreight, LocationData: world.RegionKey(x-60, y),
		}); err != nil {
			t.Fatalf("seed freight row: %v", err)
		}
	}, whAdena, nil)
	across := w.spawnFolk(t, folkTemplate("WarehouseKeeper", keeperID), -60)
	nx, ny, _ := w.keeper.Position()
	ax, ay, _ := across.Position()
	if near, far := world.RegionKey(nx, ny), world.RegionKey(ax, ay); near == far || near == 0 || far == 0 {
		t.Fatalf("keeper regions %d and %d, want two distinct regions", near, far)
	}

	frames := w.command(t, "WithdrawF")
	requireOpcodes(t, "first WithdrawF", frames, serverpackets.OpcodeActionFailed, serverpackets.OpcodeWarehouseWithdrawList, serverpackets.OpcodeActionFailed)
	if _, _, order, _ := decodeWarehouseList(t, frames[1], serverpackets.OpcodeWarehouseWithdrawList); len(order) != 0 {
		t.Fatalf("freight list at the near keeper = %v, want empty", order)
	}

	w.talkTo(t, across)
	w.openAnyNpcPage(t)
	frames = w.bypass(t, npcCommand(across, "WithdrawF"))
	requireOpcodes(t, "WithdrawF in the item's region", frames, serverpackets.OpcodeActionFailed, serverpackets.OpcodeSystemMessage, serverpackets.OpcodeActionFailed)
	if got := systemMessageID(frames[1]); got != serverpackets.SystemMessageNoItemDepositedInWH {
		t.Fatalf("WithdrawF message = %d, want NO_ITEM_DEPOSITED_IN_WH", got)
	}
}

// TestFreightDepositJudgedByTheSizeInForce opens the deposit window of
// another character's freight, shrinks the configured freight size with
// //reload config, then deposits from that window: the size in force when
// the deposit is judged refuses it, and nothing moves or is charged.
func TestFreightDepositJudgedByTheSizeInForce(t *testing.T) {
	t.Parallel()
	levels, err := admin.NewData([]admin.AccessLevel{
		{Level: 0, AllowTransaction: true},
		{Level: freightGMLevel, IsGM: true, AllowTransaction: true},
	}, []admin.Command{{Name: "admin_reload", AccessLevel: freightGMLevel}})
	if err != nil {
		t.Fatalf("admin.NewData: %v", err)
	}
	shrunk := network.PlayerConfig{StorageSlots: player.StorageSlots{Freight: 1, Configured: true}}
	w := bootFreightPrepared(t, func(srv *gameservertest.Server, sender int32, _ *player.Character) {
		setCharacterColumn(t, srv, sender, "accesslevel", freightGMLevel)
	}, whAdena, [][2]int32{{swordID, 1}, {potionID, 10}},
		gameservertest.WithAdmin(levels),
		gameservertest.WithDataReloads(network.DataReloads{Config: func() (network.PlayerConfig, error) { return shrunk, nil }}))
	sword, potion := w.items[swordID], w.items[potionID]

	frames := w.command(t, "FreightChar_"+strconv.Itoa(int(w.receiver.ID)))
	requireOpcodes(t, "FreightChar_", frames, serverpackets.OpcodeActionFailed, serverpackets.OpcodeWarehouseDepositList, serverpackets.OpcodeActionFailed)

	reload := wire.NewPacketWriter(clientpackets.OpcodeSendBypassBuildCmd)
	reload.WriteString("reload config")
	w.c.Send(reload.Bytes())
	if frames := drainFrames(t, w.c); len(frames) != 1 || textOfS1(frames[0]) != "Configs files have been reloaded." {
		t.Fatalf("//reload config answered %x, want its confirmation", opcodes(frames))
	}

	w.c.Send(encodeDeposit(whRow{sword, 1}, whRow{potion, 3}))
	requireMessage(t, "deposit over the reloaded freight size", drainFrames(t, w.c), int(quantityLimit), false)
	if s, p, a := w.held(t, sword), w.held(t, potion), w.adena(t); s != 1 || p != 10 || a != whAdena {
		t.Fatalf("after the refused deposit: sword %d potions %d adena %d, want 1, 10 and %d", s, p, a, whAdena)
	}
}

// textOfS1 returns the text of a one-text SystemMessage frame, or "".
func textOfS1(frame []byte) string {
	if frame[0] != serverpackets.OpcodeSystemMessage {
		return ""
	}
	r := wire.NewReader(frame[1:])
	if id, n, kind := r.ReadInt32(), r.ReadInt32(), r.ReadInt32(); id != serverpackets.SystemMessageS1 || n != 1 || kind != 0 {
		return ""
	}
	return r.ReadString()
}
