package lifecycle

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// Fragments naming the statements of a player's saves.
const (
	killAtAutosaveRow = "z = ?, online = ? WHERE"
	killAtLogoutRow   = "z = ?, online = ?, lastAccess = ?"
	killAtSkillState  = "INSERT INTO character_skills_save"
	killAtItems       = "INSERT INTO items"
)

// savedParts is which of a player's rows hold what its session made of them,
// rather than the stale values staleRows left there.
type savedParts struct {
	row, skills, inventory, warehouse, freight bool
	online                                     int
}

// saveKillWorld is a player in the world whose stored rows all differ from
// what its saves write.
type saveKillWorld struct {
	srv                          *gameservertest.Server
	fault                        *dbtest.Fault
	objID                        int32
	carried, warehoused, shipped int32
}

const staleSaveValue = 1

func bootSaveKill(t *testing.T) *saveKillWorld {
	t.Helper()
	fault := &dbtest.Fault{}
	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Saver", 5, 500),
		gameservertest.WithWantChars(1),
		gameservertest.WithDBFault(fault),
	)
	w := &saveKillWorld{srv: srv, fault: fault, objID: srv.SoleObjectID(t)}
	ctx := context.Background()
	w.carried, w.warehoused, w.shipped = srv.NewObjectID(), srv.NewObjectID(), srv.NewObjectID()
	for _, inst := range []item.Instance{
		{ObjectID: w.carried, Location: item.LocationInventory},
		{ObjectID: w.warehoused, Location: item.LocationWarehouse},
		{ObjectID: w.shipped, Location: item.LocationFreight},
	} {
		inst.TemplateID, inst.OwnerID, inst.Count = item.AdenaID, w.objID, 100
		if err := srv.Items.Create(ctx, w.objID, inst); err != nil {
			t.Fatalf("seed item: %v", err)
		}
	}
	// A reuse timer the selection reads, and so consumes: the next save of
	// the skill state stores it again.
	if _, err := srv.DB.ExecContext(ctx,
		`INSERT INTO character_skills_save (char_obj_id, skill_id, skill_level, effect_count, effect_cur_time, reuse_delay, systime, restore_type, class_index, buff_index) VALUES (?,?,?,?,?,?,?,?,?,?)`,
		w.objID, 248, 3, 0, 0, 3_600_000, gameservertest.BootTime().Add(time.Hour).UnixMilli(), 1, 0, 0); err != nil {
		t.Fatalf("seed saved reuse timer: %v", err)
	}
	startInWorld(t, srv.Client)
	drainUntilQuiet(t, srv.Client)
	srv.FlushItems(t)
	srv.FlushPersistence(t)

	// The rows part from the live character here, so a save that landed is
	// told from one that did not.
	for _, q := range []string{
		"UPDATE characters SET sp = ? WHERE obj_Id = ?",
		"UPDATE items SET count = ? WHERE owner_id = ?",
	} {
		if _, err := srv.DB.ExecContext(ctx, q, staleSaveValue, w.objID); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if got, want := w.saved(t), (savedParts{online: 1}); got != want {
		t.Fatalf("precondition failed: rows before the save = %+v, want %+v", got, want)
	}
	return w
}

// saved reads which rows the session's saves have written, through a handle
// the fault never touches.
func (w *saveKillWorld) saved(t *testing.T) savedParts {
	t.Helper()
	ctx := context.Background()
	var (
		p              savedParts
		sp, skillsRows int
	)
	if err := w.srv.DB.QueryRowContext(ctx, "SELECT sp, online FROM characters WHERE obj_Id = ?", w.objID).Scan(&sp, &p.online); err != nil {
		t.Fatalf("read characters row: %v", err)
	}
	if err := w.srv.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM character_skills_save WHERE char_obj_id = ?", w.objID).Scan(&skillsRows); err != nil {
		t.Fatalf("count skill state rows: %v", err)
	}
	p.row, p.skills = sp != staleSaveValue, skillsRows > 0
	for id, saved := range map[int32]*bool{w.carried: &p.inventory, w.warehoused: &p.warehouse, w.shipped: &p.freight} {
		var count int
		if err := w.srv.DB.QueryRowContext(ctx, "SELECT count FROM items WHERE object_id = ?", id).Scan(&count); err != nil {
			t.Fatalf("read item %d: %v", id, err)
		}
		*saved = count != staleSaveValue
	}
	return p
}

// TestKillDuringLogoutSavesKeepsWhatLanded ends every database write from one
// statement of a logout's saves on, as a process killed there would. What the
// player's lane wrote before it stays and nothing after it lands, which pins
// the order of the saves: the characters row with its offline mark, the skill
// state, the inventory, the warehouse, the freight. A row
// that merely fails does not hold back the saves behind it.
func TestKillDuringLogoutSavesKeepsWhatLanded(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		at   func(*dbtest.Fault)
		want savedParts
	}{
		{"before the row", func(f *dbtest.Fault) { f.ArmAtNth(killAtLogoutRow, 1) }, savedParts{online: 1}},
		{"before the skill state", func(f *dbtest.Fault) { f.ArmAtNth(killAtSkillState, 1) }, savedParts{row: true}},
		{"before the inventory", func(f *dbtest.Fault) { f.ArmAtNth(killAtItems, 1) }, savedParts{row: true, skills: true}},
		{"before the warehouse", func(f *dbtest.Fault) { f.ArmAtNth(killAtItems, 2) }, savedParts{row: true, skills: true, inventory: true}},
		{"before the freight", func(f *dbtest.Fault) { f.ArmAtNth(killAtItems, 3) }, savedParts{row: true, skills: true, inventory: true, warehouse: true}},
		{"after them all", func(*dbtest.Fault) {}, savedParts{row: true, skills: true, inventory: true, warehouse: true, freight: true}},
		{"row alone fails", func(f *dbtest.Fault) { f.FailNth(killAtLogoutRow, 1) }, savedParts{skills: true, inventory: true, warehouse: true, freight: true, online: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := bootSaveKill(t)
			tc.at(w.fault)
			w.srv.Client.Send(clientwire.SingleOpcode(clientpackets.OpcodeLogout))
			readUntilOpcode(t, w.srv.Client, serverpackets.OpcodeLeaveWorld)
			w.srv.Client.ExpectClosed()
			if got := w.saved(t); got != tc.want {
				t.Fatalf("rows saved = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestKillDuringAutosaveKeepsWhatLanded is the same for an autosave, which
// writes the characters row, still online, then the skill state, and leaves
// the item rows to their own task.
func TestKillDuringAutosaveKeepsWhatLanded(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		at   func(*dbtest.Fault)
		want savedParts
	}{
		{"before the row", func(f *dbtest.Fault) { f.ArmAtNth(killAtAutosaveRow, 1) }, savedParts{online: 1}},
		{"before the skill state", func(f *dbtest.Fault) { f.ArmAtNth(killAtSkillState, 1) }, savedParts{row: true, online: 1}},
		{"after them all", func(*dbtest.Fault) {}, savedParts{row: true, skills: true, online: 1}},
		{"row alone fails", func(f *dbtest.Fault) { f.FailNth(killAtAutosaveRow, 1) }, savedParts{skills: true, online: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := bootSaveKill(t)
			tc.at(w.fault)
			w.srv.TickAutosave(t)
			if got := w.saved(t); got != tc.want {
				t.Fatalf("rows saved = %+v, want %+v", got, tc.want)
			}
		})
	}
}
