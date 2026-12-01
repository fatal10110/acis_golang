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
