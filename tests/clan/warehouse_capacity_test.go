package clan

import (
	"context"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// TestClanWarehouseDepositJudgedByTheSizeInForce opens the clan deposit
// window, shrinks the configured clan warehouse size with //reload config,
// then deposits from that window: the size in force when the deposit is
// judged refuses it, and the clan warehouse stays empty.
func TestClanWarehouseDepositJudgedByTheSizeInForce(t *testing.T) {
	const gmLevel = 7
	levels, err := admin.NewData([]admin.AccessLevel{
		{Level: 0, AllowTransaction: true},
		{Level: gmLevel, IsGM: true, AllowTransaction: true},
	}, []admin.Command{{Name: "admin_reload", AccessLevel: gmLevel}})
	if err != nil {
		t.Fatalf("admin.NewData: %v", err)
	}
	shrunk := player.DefaultStorageSlots
	shrunk.ClanWarehouse = 1
	w := bootClanWarehouse(t, map[int32]int32{potionID: 10, swordID: 1}, nil,
		gameservertest.WithAdmin(levels),
		gameservertest.WithDataReloads(network.DataReloads{Config: func() (network.PlayerConfig, error) {
			return network.PlayerConfig{StorageSlots: shrunk}, nil
		}}))
	w.raiseLevel(t)
	w.talkToKeeper(t, w.leader, w.leaderID)
	w.keeperCommand(t, w.leader, "DepositC")

	gmID := w.srv.SeedCharacterFor(t, "gmaster", "Overseer", 1, 0).ID
	if _, err := w.srv.DB.ExecContext(context.Background(), "UPDATE characters SET accesslevel = ? WHERE obj_Id = ?", gmLevel, gmID); err != nil {
		t.Fatalf("set access level: %v", err)
	}
	gm := w.srv.DialClient(t, "gmaster", 1)
	startInWorld(t, gm)
	drainFrames(t, gm)
	reload := wire.NewPacketWriter(clientpackets.OpcodeSendBypassBuildCmd)
	reload.WriteString("reload config")
	gm.Send(reload.Bytes())
	if got := opcodes(drainFrames(t, gm)); !slices.Contains(got, byte(serverpackets.OpcodeSystemMessage)) {
		t.Fatalf("//reload config answered %x, want its confirmation", got)
	}
	drainFrames(t, w.leader)

	w.leader.Send(encodeWarehouseRows(clientpackets.OpcodeSendWarehouseDeposit, whRow{w.leaderItems[potionID], 5}, whRow{w.leaderItems[swordID], 1}))
	if ids := messages(t, drainFrames(t, w.leader)); !slices.Equal(ids, []int{serverpackets.SystemMessageYouHaveExceededQuantityThatCanBeInputted}) {
		t.Fatalf("deposit over the reloaded clan warehouse size = %v, want YOU_HAVE_EXCEEDED_QUANTITY_THAT_CAN_BE_INPUTTED", ids)
	}
	if counts, _ := w.clanRows(t); len(counts) != 0 {
		t.Fatalf("clan warehouse rows = %v, want none", counts)
	}
}
