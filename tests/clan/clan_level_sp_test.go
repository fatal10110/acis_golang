package clan

import (
	"context"
	"database/sql"
	"testing"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/persist"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/datapack"
)

// storedSP reads the SP on the founder's characters row, or on its
// character_subclasses row when classIndex names a subclass. It reads the row
// as it stands, without waiting for queued writes.
func storedSP(t *testing.T, w *clanWorld, classIndex int) int {
	t.Helper()
	query, args := `SELECT sp FROM characters WHERE obj_Id = ?`, []any{w.leaderID}
	if classIndex > 0 {
		query = `SELECT sp FROM character_subclasses WHERE char_obj_id = ? AND class_index = ?`
		args = append(args, classIndex)
	}
	var sp int
	if err := w.srv.DB.QueryRowContext(context.Background(), query, args...).Scan(&sp); err != nil {
		t.Fatalf("read stored sp: %v", err)
	}
	return sp
}

// storedLevel reads clanID's stored level as it stands.
func storedLevel(t *testing.T, w *clanWorld, clanID int32) int {
	t.Helper()
	var level int
	if err := w.srv.DB.QueryRowContext(context.Background(), `SELECT clan_level FROM clan_data WHERE clan_id = ?`, clanID).Scan(&level); err != nil {
		t.Fatalf("read stored clan level: %v", err)
	}
	return level
}

// TestRaiseClanLevelStoresTheSPPaid raises a level 0 clan. Before any
// character save, the leader's row carries the SP left after the price, beside
// the clan's new level.
func TestRaiseClanLevelStoresTheSPPaid(t *testing.T) {
	t.Parallel()
	w := bootClanWorld(t, 10, 30500, 650000)
	clanID := w.found(t, "Knights")

	w.masterCommand(t, "increase_clan_level")
	w.srv.FlushPersistence(t)

	if sp := storedSP(t, w, 0); sp != 500 {
		t.Fatalf("stored sp = %d, want 500", sp)
	}
	if level := storedLevel(t, w, clanID); level != 1 {
		t.Fatalf("stored clan level = %d, want 1", level)
	}
}

// TestRaiseClanLevelOnASubclassStoresTheSPOnItsRow raises a clan's level
// while the leader plays a subclass: the SP paid is the subclass's, stored on
// its row, and the base class's row keeps its own.
func TestRaiseClanLevelOnASubclassStoresTheSPOnItsRow(t *testing.T) {
	t.Parallel()
	w := bootClanWorld(t, 10, 30500, 650000, gameservertest.WithClanSeed(func(db *sql.DB) {
		seedStatements(t, db,
			"UPDATE characters SET base_class = 1 WHERE char_name = 'Founder'",
			"INSERT INTO character_subclasses (char_obj_id, class_id, exp, sp, level, class_index) SELECT obj_Id, 0, exp, sp, level, 1 FROM characters WHERE char_name = 'Founder'",
			"UPDATE characters SET sp = 777 WHERE char_name = 'Founder'",
		)
	}))
	clanID := w.found(t, "Knights")

	w.masterCommand(t, "increase_clan_level")
	w.srv.FlushPersistence(t)

	if sp := storedSP(t, w, 1); sp != 500 {
		t.Fatalf("subclass row sp = %d, want 500", sp)
	}
	if sp := storedSP(t, w, 0); sp != 777 {
		t.Fatalf("base class row sp = %d, want 777 untouched", sp)
	}
	if level := storedLevel(t, w, clanID); level != 1 {
		t.Fatalf("stored clan level = %d, want 1", level)
	}
}

// TestRaiseClanLevelWritesBehindTheLeadersSaves holds the leader's
// persistence lane, which every save of the character runs on, over a
// level-up. The payment waits there with them, so no older SP lands after a
// newer save; and a level a game master sets meanwhile, stored ahead of the
// held payment, is still the one stored once both ran.
func TestRaiseClanLevelWritesBehindTheLeadersSaves(t *testing.T) {
	t.Parallel()
	data, err := gamexml.LoadAdminData(datapack.Path(t, "data", "xml"))
	if err != nil {
		t.Fatalf("load admin data: %v", err)
	}
	w := bootClanWorld(t, 10, 30500, 650000, gameservertest.WithAdmin(data))
	gmID := w.srv.SeedCharacterFor(t, "gm", "Admin", 10, 0).ID
	if _, err := w.srv.DB.ExecContext(context.Background(), "UPDATE characters SET accesslevel = 7 WHERE obj_Id = ?", gmID); err != nil {
		t.Fatalf("set access level: %v", err)
	}
	// Founded once the game master has its id, so the clan's id is not on
	// the leader's persistence lane.
	clanID := w.found(t, "Knights")
	if persist.LaneIndex(clanID) == persist.LaneIndex(w.leaderID) {
		t.Fatalf("clan %d and leader %d share a lane, so holding one holds both", clanID, w.leaderID)
	}
	gm := w.srv.DialClient(t, "gm", 1)
	startInWorld(t, gm)
	aw := &adminClanWorld{clanWorld: w, gm: gm, gmID: gmID}
	aw.selectFor(t, w.leaderID)
	drainFrames(t, w.leader)

	release := w.srv.HoldPersistenceLane(t, w.leaderID)
	w.masterCommand(t, "increase_clan_level")
	if sp, level := storedSP(t, w, 0), storedLevel(t, w, clanID); sp != 30500 || level != 0 {
		t.Fatalf("with the leader's lane held, stored sp %d and level %d, want 30500 and 0", sp, level)
	}
	gm.Send(encodeBuildCmd("pledge level 3"))
	drainFrames(t, gm)
	// The row is written behind on the clan's lane, which is not the held one.
	w.srv.HoldPersistenceLane(t, clanID)()
	if level := storedLevel(t, w, clanID); level != 3 {
		t.Fatalf("stored clan level after //pledge level = %d, want 3", level)
	}

	release()
	// The first wait runs the held payment, the second the write it queues.
	w.srv.FlushPersistence(t)
	w.srv.FlushPersistence(t)
	if sp := storedSP(t, w, 0); sp != 500 {
		t.Fatalf("stored sp = %d, want 500", sp)
	}
	if level := storedLevel(t, w, clanID); level != 3 {
		t.Fatalf("stored clan level = %d, want the newer 3", level)
	}
}

// TestRaiseClanLevelSPDoesNotLandOverANewerSave holds the clan's persistence
// lane over a level-up, then changes the leader's SP and saves the leader. The
// payment does not wait on the clan's side, where it could run after that save:
// the newer SP is the one stored once every write ran.
func TestRaiseClanLevelSPDoesNotLandOverANewerSave(t *testing.T) {
	t.Parallel()
	data, err := gamexml.LoadAdminData(datapack.Path(t, "data", "xml"))
	if err != nil {
		t.Fatalf("load admin data: %v", err)
	}
	w := bootClanWorld(t, 10, 30500, 650000, gameservertest.WithAdmin(data))
	gmID := w.srv.SeedCharacterFor(t, "gm", "Admin", 10, 0).ID
	if _, err := w.srv.DB.ExecContext(context.Background(), "UPDATE characters SET accesslevel = 7 WHERE obj_Id = ?", gmID); err != nil {
		t.Fatalf("set access level: %v", err)
	}
	// Founded once the game master has its id, so the clan's id is not on
	// the leader's persistence lane.
	clanID := w.found(t, "Knights")
	if persist.LaneIndex(clanID) == persist.LaneIndex(w.leaderID) {
		t.Fatalf("clan %d and leader %d share a lane, so holding one holds both", clanID, w.leaderID)
	}
	gm := w.srv.DialClient(t, "gm", 1)
	startInWorld(t, gm)
	aw := &adminClanWorld{clanWorld: w, gm: gm, gmID: gmID}
	aw.selectFor(t, w.leaderID)
	drainFrames(t, w.leader)

	release := w.srv.HoldPersistenceLane(t, clanID)
	w.masterCommand(t, "increase_clan_level")
	gm.Send(encodeBuildCmd("set sp 900"))
	drainFrames(t, gm)
	w.srv.QueueAutosave()
	// A hold on the leader's lane starts once the save queued there has run.
	w.srv.HoldPersistenceLane(t, w.leaderID)()
	if sp := storedSP(t, w, 0); sp != 900 {
		t.Fatalf("stored sp after the save = %d, want 900", sp)
	}

	release()
	// The first wait runs what the clan's lane held, the second what it queues.
	w.srv.FlushPersistence(t)
	w.srv.FlushPersistence(t)
	if sp := storedSP(t, w, 0); sp != 900 {
		t.Fatalf("stored sp = %d, want the newer 900", sp)
	}
	if level := storedLevel(t, w, clanID); level != 1 {
		t.Fatalf("stored clan level = %d, want 1", level)
	}
}
