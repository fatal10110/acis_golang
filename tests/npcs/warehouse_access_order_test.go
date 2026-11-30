package npcs

import (
	"context"
	"strconv"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/item"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestStoreAccessRefusalOrder pins where the access gate of a deposit, a
// withdrawal and a package stands for a character carrying karma with
// KarmaPlayerCanUseWareHouse off and an access level without the
// transaction right. The private warehouse is not gated, so its deposit and
// withdrawal fall through to the silent karma refusal. A freight is: its
// deposit, its withdrawal and a package beside the keeper are told the
// player is not authorized, the access refusal answering before the karma
// one. A package with no keeper selected is refused silently before the
// access gate. Nothing moves.
func TestStoreAccessRefusalOrder(t *testing.T) {
	t.Parallel()
	levels, err := admin.NewData([]admin.AccessLevel{{Level: 0, Name: "User", NameColor: "FFFFFF", TitleColor: "FFFF77", GiveDamage: true}}, nil)
	if err != nil {
		t.Fatalf("admin.NewData: %v", err)
	}
	var stored, shipped int32
	w := bootFreightPrepared(t, func(srv *gameservertest.Server, sender int32, _ *player.Character) {
		setCharacterColumn(t, srv, sender, "karma", 240)
		stored, shipped = srv.NewObjectID(), srv.NewObjectID()
		for _, row := range []item.Instance{
			{ObjectID: stored, TemplateID: swordID, OwnerID: sender, Count: 1, Location: item.LocationWarehouse},
			{ObjectID: shipped, TemplateID: swordID, OwnerID: sender, Count: 1, Location: item.LocationFreight},
		} {
			if err := srv.Items.Create(context.Background(), sender, row); err != nil {
				t.Fatalf("seed stored row: %v", err)
			}
		}
	}, freightAdena, [][2]int32{{potionID, 10}}, gameservertest.WithAdmin(levels), gameservertest.WithKarmaServiceGates(false, false, false))
	potion := w.items[potionID]
	silent := func(what string) {
		t.Helper()
		if frames := drainFrames(t, w.c); len(frames) != 0 {
			t.Fatalf("%s answered %x, want nothing", what, opcodes(frames))
		}
	}
	refused := func(what string) {
		t.Helper()
		requireMessage(t, what, drainFrames(t, w.c), serverpackets.SystemMessageNotAuthorizedToDoThat, false)
	}

	requireOpcodes(t, "DepositP", w.command(t, "DepositP"), serverpackets.OpcodeActionFailed, serverpackets.OpcodeWarehouseDepositList, serverpackets.OpcodeActionFailed)
	w.c.Send(encodeDeposit(whRow{potion, 1}))
	silent("private deposit with karma")
	requireOpcodes(t, "WithdrawP", w.command(t, "WithdrawP"), serverpackets.OpcodeWarehouseWithdrawList, serverpackets.OpcodeActionFailed, serverpackets.OpcodeActionFailed)
	w.c.Send(encodeWithdraw(whRow{stored, 1}))
	silent("private withdrawal with karma")

	requireOpcodes(t, "FreightChar_", w.command(t, "FreightChar_"+strconv.Itoa(int(w.receiver.ID))), serverpackets.OpcodeActionFailed, serverpackets.OpcodeWarehouseDepositList, serverpackets.OpcodeActionFailed)
	w.c.Send(encodeDeposit(whRow{potion, 1}))
	refused("freight deposit")
	w.command(t, "WithdrawF")
	w.c.Send(encodeWithdraw(whRow{shipped, 1}))
	refused("freight withdrawal")
	w.c.Send(encodePackageSend(w.receiver.ID, whRow{potion, 1}))
	refused("package beside the keeper")

	merchant := w.spawnFolk(t, folkTemplate("Merchant", 30001), -50)
	w.talkTo(t, merchant)
	w.c.Send(encodePackageSend(w.receiver.ID, whRow{potion, 1}))
	silent("package beside a merchant")

	if p, s, f, a := w.held(t, potion), w.held(t, stored), w.held(t, shipped), w.adena(t); p != 10 || s != 0 || f != 0 || a != freightAdena {
		t.Fatalf("after the refusals: potions %d, stored sword %d, shipped sword %d, adena %d; want 10, 0, 0 and %d", p, s, f, a, freightAdena)
	}
	if got := rowsAt(saved(t, w.srv, w.receiver.ID), item.LocationFreight); len(got) != 0 {
		t.Fatalf("receiver's saved freight = %v, want empty", got)
	}
}
