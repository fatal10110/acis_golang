package petition

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/dbtest"
	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

const (
	petitionWriteLog = "petition: write petition"
	petitionDropLog  = "petition: drop petition"
)

// assertPetitionsStored checks the stored petitions against the ones held,
// once the persistence lanes drain.
func (r *rig) assertPetitionsStored(t *testing.T, what string) {
	t.Helper()
	r.srv.FlushPersistence(t)
	got, err := gamesql.NewPetitionStore(r.srv.DB).Load(context.Background())
	if err != nil {
		t.Fatalf("%s: load petitions: %v", what, err)
	}
	want := r.srv.Petitions.Records()
	if (len(got) != 0 || len(want) != 0) && !reflect.DeepEqual(got, want) {
		t.Fatalf("%s: stored petitions = %+v, want %+v", what, got, want)
	}
}

// assertLogged checks how often the server logged msg.
func (r *rig) assertLogged(t *testing.T, msg string, want int) {
	t.Helper()
	if got := strings.Count(r.srv.LogText(), msg); got != want {
		t.Fatalf("%q logged %d times, want %d:\n%s", msg, got, want, r.srv.LogText())
	}
}

// TestPetitionWritesRetryAFailedTransaction pins that a petition, a chat
// line and a drop the database fails once are written again, not dropped,
// and that running any of the writes twice leaves the same rows.
func TestPetitionWritesRetryAFailedTransaction(t *testing.T) {
	fault := &dbtest.Fault{}
	r := boot(t, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	r.enterAll(t)
	ctx := context.Background()
	store := gamesql.NewPetitionStore(r.srv.DB)

	fault.FailNth("INSERT INTO petition", 1)
	id := r.submit(t)
	r.assertPetitionsStored(t, "submit")
	r.assertLogged(t, petitionWriteLog, 1)

	exchange(t, r.gm, encodeBuildCmd("petition join "+itoa(id)))
	collect(t, r.player)
	exchange(t, r.player, encodeSay2(sayPetitionPlayer, "my sword is gone"))
	collect(t, r.gm)
	r.srv.FlushPersistence(t)
	// The line after the first is stored on its own, so its retry has to
	// carry it again.
	fault.FailNth("INSERT INTO petition_message", 1)
	exchange(t, r.gm, encodeSay2(sayPetitionPlayer, "looking into it"))
	collect(t, r.player)
	r.assertPetitionsStored(t, "second chat line")
	r.assertLogged(t, petitionWriteLog, 2)

	held := r.srv.Petitions.Records()
	for _, from := range []int{1, 1, 0, 0} {
		if err := store.SavePetition(ctx, held[0], from); err != nil {
			t.Fatalf("save again from line %d: %v", from, err)
		}
		r.assertPetitionsStored(t, "save again")
	}

	exchange(t, r.gm, encodePetitionCancel())
	collect(t, r.player)
	r.srv.FlushPersistence(t)
	fault.FailNth("DELETE FROM petition", 1)
	exchange(t, r.gm, encodeBuildCmd("petition reset"))
	r.assertPetitionsStored(t, "reset")
	r.assertLogged(t, petitionDropLog, 1)
	if got := len(r.srv.Petitions.Records()); got != 0 {
		t.Fatalf("petitions held after the reset = %d, want 0", got)
	}
	if err := store.DeletePetition(ctx, id); err != nil {
		t.Fatalf("delete again: %v", err)
	}
	r.assertPetitionsStored(t, "delete again")
}

// TestFailingPetitionWriteIsHeld pins that a petition the database keeps
// failing is run three times and logged, and that the petition's next write
// lands after it.
func TestFailingPetitionWriteIsHeld(t *testing.T) {
	fault := &dbtest.Fault{}
	r := boot(t, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	r.enterAll(t)

	fault.Arm()
	id := r.submit(t)
	r.srv.FlushPersistence(t)
	fault.Disarm()
	r.assertLogged(t, petitionWriteLog, 3)
	stored, err := gamesql.NewPetitionStore(r.srv.DB).Load(context.Background())
	if err != nil || len(stored) != 0 {
		t.Fatalf("stored after the failing submit = %+v (%v), want none", stored, err)
	}

	exchange(t, r.gm, encodeBuildCmd("petition view "+itoa(id)))
	r.assertPetitionsStored(t, "view")
	r.assertLogged(t, petitionWriteLog, 3)
}

// TestHeldPetitionWriteKeepsItsChatLines fails the write of a chat line, then
// has a second line said: a save carries only the lines no earlier one did, so
// the first is stored only because its write is held and runs again first.
func TestHeldPetitionWriteKeepsItsChatLines(t *testing.T) {
	fault := &dbtest.Fault{}
	r := boot(t, gameservertest.WithDBFault(fault), gameservertest.WithCapturedLog())
	r.enterAll(t)
	id := r.submit(t)
	exchange(t, r.gm, encodeBuildCmd("petition join "+itoa(id)))
	collect(t, r.player)
	r.srv.FlushPersistence(t)

	fault.Arm()
	exchange(t, r.player, encodeSay2(sayPetitionPlayer, "my sword is gone"))
	collect(t, r.gm)
	r.srv.FlushPersistence(t)
	exchange(t, r.gm, encodeSay2(sayPetitionPlayer, "looking into it"))
	collect(t, r.player)
	r.srv.FlushPersistence(t)
	fault.Disarm()
	if got := r.srv.HeldWrites(); got != 2 {
		t.Fatalf("held writes = %d, want both lines'", got)
	}

	r.srv.RetryHeldWrites(t)
	if got := len(r.srv.Petitions.Records()[0].Messages); got < 2 {
		t.Fatalf("petition holds %d lines, want both said", got)
	}
	r.assertPetitionsStored(t, "retry")
}

// TestPetitionWriteOutlastsAStalledRow pins that a petition a loaded
// database holds for 2.5 s is stored by its first attempt.
func TestPetitionWriteOutlastsAStalledRow(t *testing.T) {
	r := boot(t, gameservertest.WithCapturedLog())
	r.enterAll(t)
	const trigger = "petition_stalled_row"
	if _, err := r.srv.DB.ExecContext(context.Background(),
		"CREATE TRIGGER "+trigger+" BEFORE INSERT ON petition FOR EACH ROW SET @slept = SLEEP(2.5)"); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	t.Cleanup(func() {
		if _, err := r.srv.DB.ExecContext(context.Background(), "DROP TRIGGER IF EXISTS "+trigger); err != nil {
			t.Errorf("drop trigger: %v", err)
		}
	})

	r.submit(t)
	r.assertPetitionsStored(t, "submit")
	r.assertLogged(t, petitionWriteLog, 0)
}
