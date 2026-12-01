package petition

import (
	"context"
	"reflect"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/social/petition"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
)

// TestPetitionsWrittenAsChanged pins the petition write-through (#4706):
// after each submit, join, chat line, close, vote, cancel and reset the
// petition and petition_message rows match the petitions held once the
// persistence lanes drain, with no shutdown save. The shutdown flush that
// follows neither duplicates a row nor puts back a dropped petition, and a
// server killed without it boots again with the petitions it held.
func TestPetitionsWrittenAsChanged(t *testing.T) {
	r := boot(t)
	r.enterAll(t)
	store := gamesql.NewPetitionStore(r.srv.DB)
	assertStored := func(what string) []petition.Record {
		t.Helper()
		r.srv.FlushPersistence(t)
		got, err := store.Load(context.Background())
		if err != nil {
			t.Fatalf("%s: load petitions: %v", what, err)
		}
		want := r.srv.Petitions.Records()
		if len(got) != 0 || len(want) != 0 {
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s: stored petitions = %+v, want %+v", what, got, want)
			}
		}
		return got
	}

	first := r.submit(t)
	if stored := assertStored("submit"); len(stored) != 1 || stored[0].State != petition.Pending {
		t.Fatalf("stored after the submit = %+v, want one pending petition", stored)
	}
	exchange(t, r.gm, encodeBuildCmd("petition join "+itoa(first)))
	collect(t, r.player)
	exchange(t, r.player, encodeSay2(sayPetitionPlayer, "my sword is gone"))
	collect(t, r.gm)
	exchange(t, r.gm, encodeSay2(sayPetitionPlayer, "looking into it"))
	collect(t, r.player)
	if stored := assertStored("chat"); len(stored[0].Messages) != 2 || stored[0].State != petition.Accepted {
		t.Fatalf("stored after the chat = %+v, want an accepted petition with two lines", stored)
	}
	exchange(t, r.gm, encodePetitionCancel())
	collect(t, r.player)
	assertStored("close")
	exchange(t, r.player, encodeVote(4, "thanks"))
	if stored := assertStored("vote"); stored[0].Feedback != "thanks" {
		t.Fatalf("stored after the vote = %+v, want its feedback", stored)
	}

	second := r.submit(t)
	exchange(t, r.player, encodePetitionCancel())
	collect(t, r.gm)
	if stored := assertStored("cancel"); len(stored) != 2 || stored[1].ID != second || stored[1].State != petition.Cancelled {
		t.Fatalf("stored after the cancel = %+v, want the cancelled petition", stored)
	}
	exchange(t, r.gm, encodeBuildCmd("petition reset"))
	if stored := assertStored("reset"); len(stored) != 0 {
		t.Fatalf("stored after the reset = %+v, want none", stored)
	}

	third := r.submit(t)
	exchange(t, r.gm, encodeBuildCmd("petition join "+itoa(third)))
	collect(t, r.player)
	exchange(t, r.player, encodeSay2(sayPetitionPlayer, "again"))
	collect(t, r.gm)
	held := assertStored("second consultation")

	// The shutdown flush writes what the lanes already wrote.
	r.srv.SavePetitions(t)
	if got, err := store.Load(context.Background()); err != nil || !reflect.DeepEqual(got, held) {
		t.Fatalf("stored after the shutdown flush = %+v (%v), want %+v", got, err, held)
	}

	// A killed server never runs the shutdown flush; the next boot loads
	// what the lanes wrote.
	r.srv.Halt(t)
	next := gameservertest.Boot(t, gameservertest.WithWantChars(1))
	loaded := next.Petitions.Records()
	if len(loaded) != 1 || loaded[0].ID != third || len(loaded[0].Messages) != 1 || loaded[0].Messages[0].Text != "again" {
		t.Fatalf("petitions after a killed server = %+v, want petition %d with its line", loaded, third)
	}
}

// TestPetitionDropAndReadWrittenAsChanged pins two more writes of the
// petition write-through (#4706), with no shutdown save: a game master
// opening a petition stores it as read, and the cancelled petition a player
// no longer keeps loses its petition and petition_message rows.
func TestPetitionDropAndReadWrittenAsChanged(t *testing.T) {
	r := boot(t)
	r.enterAll(t)
	ctx := context.Background()
	unread := func(id int32) int {
		t.Helper()
		r.srv.FlushPersistence(t)
		var v int
		if err := r.srv.DB.QueryRowContext(ctx, "SELECT is_unread FROM petition WHERE oid = ?", id).Scan(&v); err != nil {
			t.Fatalf("read is_unread of %d: %v", id, err)
		}
		return v
	}
	rows := func(id int32) (petitions, messages int) {
		t.Helper()
		r.srv.FlushPersistence(t)
		if err := r.srv.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM petition WHERE oid = ?", id).Scan(&petitions); err != nil {
			t.Fatalf("count petition rows of %d: %v", id, err)
		}
		if err := r.srv.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM petition_message WHERE petition_oid = ?", id).Scan(&messages); err != nil {
			t.Fatalf("count petition_message rows of %d: %v", id, err)
		}
		return petitions, messages
	}

	viewed := r.submit(t)
	if got := unread(viewed); got != 1 {
		t.Fatalf("is_unread after the submit = %d, want 1", got)
	}
	exchange(t, r.gm, encodeBuildCmd("petition view "+itoa(viewed)))
	if got := unread(viewed); got != 0 {
		t.Fatalf("is_unread after the game master opened it = %d, want 0", got)
	}
	exchange(t, r.player, encodePetitionCancel())
	collect(t, r.gm)

	// The viewed petition is the oldest of six cancelled ones; the player
	// keeps the five most recent.
	var ids []int32
	for range 5 {
		ids = append(ids, r.submit(t))
		exchange(t, r.player, encodePetitionCancel())
	}
	collect(t, r.gm)
	if p, m := rows(viewed); p != 0 || m != 0 {
		t.Fatalf("rows of the dropped petition %d = %d petition, %d petition_message, want none", viewed, p, m)
	}
	for _, id := range ids {
		if p, _ := rows(id); p != 1 {
			t.Fatalf("rows of kept petition %d = %d, want 1", id, p)
		}
	}
}
