package siege

import (
	"context"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/castle"
	castledata "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/castle"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/rs/zerolog"
)

// twoArtifactWorld is a siege engine over Gludio (1), owned by lords and
// attacked by rivals and others, with two artifacts placed as objects 501
// and 502, its siege started.
func twoArtifactWorld(t *testing.T) *world {
	t.Helper()
	return twoArtifactWorldStoring(t, nil)
}

// twoArtifactWorldStoring is twoArtifactWorld writing the castles to store,
// nil for none.
func twoArtifactWorldStoring(t *testing.T, store castle.Store) *world {
	t.Helper()
	var artifacts []castledata.Artifact
	for _, pos := range []string{"10;0;0;0", "-10;0;0;32768"} {
		a, err := castledata.NewArtifact(35322, pos)
		if err != nil {
			t.Fatal(err)
		}
		artifacts = append(artifacts, a)
	}
	gludio, err := castledata.NewCastle(castledata.CastleAttrs{ID: 1, Alias: "gludio_castle", Name: "Gludio Castle"}, artifacts, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := castledata.NewTable([]*castledata.Castle{gludio})
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, clans: testClans(), store: &recordingStore{}, notes: &recordingNotifier{}}
	w.castles = castle.NewManager(data, w.clans, store, nil, zerolog.Nop())
	w.castles.Restore([]castle.Row{{ID: 1, SiegeDate: saturday.UnixMilli()}}, []castle.Owner{{ClanID: lords, CastleID: 1}})
	next := int32(500)
	if placed := w.castles.SpawnArtifacts(func(castledata.Artifact) (int32, bool) { next++; return next, true }); placed != 2 {
		t.Fatalf("placed %d artifacts, want 2", placed)
	}
	form, err := zone.NewCuboid(-1000, 1000, -1000, 1000, -1000, 1000)
	if err != nil {
		t.Fatal(err)
	}
	w.field = zone.NewSiege(11, form)
	w.field.ResidenceID = 1
	w.e = New(DefaultConfig(), w.castles, w.clans, []*zone.Siege{w.field}, w.store, nil, zerolog.Nop())
	if err := w.e.Restore(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int32{rivals, others} {
		if _, refused := w.siege(1).RegisterAttacker(w.clan(id)); refused {
			t.Fatalf("%#x refused", id)
		}
	}
	w.start(saturday.Add(-time.Second))
	w.siege(1).Start()
	w.notes.take()
	return w
}

// TestEngrave pins Castle.engrave: each engraving tells the attackers, then
// the owner and the defenders, that the clan engraved the ruler; the clan
// takes the castle only once every artifact carries its ruler, which wipes
// them all. The castle changing hands is told behind the engraving and
// ahead of what the siege's turn to its new owner tells (Castle.setOwner).
// An object that is not one of the castle's artifacts records and tells
// nothing.
func TestEngrave(t *testing.T) {
	w := twoArtifactWorld(t)
	gludio := w.siege(1)
	const (
		before = "tell [Rivals,Others] 285 "
		owner  = "tell [Lords] 285 "
	)
	steps := []struct {
		clan     int32
		artifact int32
		owner    int32
		want     []string
	}{
		{rivals, 999, lords, nil},
		{rivals, 501, lords, []string{before + "Rivals", owner + "Rivals"}},
		{others, 502, lords, []string{before + "Others", owner + "Others"}},
		{rivals, 502, rivals, []string{
			before + "Rivals", owner + "Rivals",
			"seized by 0x10000002 from leader 77",
			"tell [Rivals,Others] 1190",
			"state [Lords,Others]=1",
			"state [Rivals]=2",
		}},
		// Taking the castle wiped 501 too.
		{others, 502, rivals, []string{"tell [Lords,Others] 285 Others", "tell [Rivals] 285 Others"}},
	}
	for i, s := range steps {
		gludio.Engrave(w.clan(s.clan), s.artifact)
		if got := gludio.Castle().OwnerID(); got != s.owner {
			t.Fatalf("step %d: Gludio owner = %#x, want %#x", i, got, s.owner)
		}
		expectLines(t, "engrave", w.notes.take(), s.want)
	}
}

// TestEngraveByCastleOwner pins an engraving winning the castle for a clan
// that owns another by then: the rulers are wiped, but the castle stays its
// owner's and nothing more is told.
func TestEngraveByCastleOwner(t *testing.T) {
	w := twoArtifactWorld(t)
	gludio := w.siege(1)
	gludio.Engrave(w.clan(rivals), 501)
	w.clan(rivals).SetCastleID(2)
	w.notes.take()
	gludio.Engrave(w.clan(rivals), 502)
	expectLines(t, "engrave", w.notes.take(), []string{"tell [Rivals,Others] 285 Rivals", "tell [Lords] 285 Rivals"})
	if got := gludio.Castle().OwnerID(); got != lords {
		t.Fatalf("Gludio owner = %#x, want lords", got)
	}
	if gludio.Side(lords) != SideOwner || gludio.Side(rivals) != SideAttacker {
		t.Fatalf("sides: lords %s, rivals %s; want OWNER, ATTACKER", gludio.Side(lords), gludio.Side(rivals))
	}
}

// TestGiveCastle pins a castle given away by hand during its siege: the
// given witness, not the notifier, is told of it before the siege turns to
// its new owner, and a clan owning a castle is given none.
func TestGiveCastle(t *testing.T) {
	w := twoArtifactWorld(t)
	gludio := w.siege(1)
	witness := &recordingNotifier{}
	if gludio.GiveCastle(w.clan(lords), witness) {
		t.Fatal("a clan owning a castle was given one")
	}
	expectLines(t, "refused witness", witness.take(), nil)
	expectLines(t, "refused", w.notes.take(), nil)
	if !gludio.GiveCastle(w.clan(rivals), witness) {
		t.Fatal("Rivals were not given Gludio")
	}
	expectLines(t, "witness", witness.take(), []string{"seized by 0x10000002 from leader 77"})
	expectLines(t, "siege", w.notes.take(), []string{
		"tell [Rivals,Others] 1190",
		"state [Lords,Others]=1",
		"state [Rivals]=2",
	})
}

// TestSiegeEndWipesEngravings pins the end of Siege.endSiege: the rulers
// engraved on the castle's artifacts are wiped, so a clan holding one
// artifact when the siege ends must engrave both again.
func TestSiegeEndWipesEngravings(t *testing.T) {
	w := twoArtifactWorld(t)
	gludio := w.siege(1)
	gludio.Engrave(w.clan(rivals), 501)
	if got := gludio.Castle().OwnerID(); got != lords {
		t.Fatalf("one artifact gave Gludio to %#x", got)
	}
	gludio.End()
	w.e.mu.Lock()
	left := len(gludio.engraved)
	w.e.mu.Unlock()
	if left != 0 {
		t.Fatalf("%d engravings outlived the siege's end", left)
	}
}

// TestEngraveAfterEnd pins that an engraving landing once the siege is over
// records and tells nothing and takes no castle, though the check its cast
// ran passed while the siege was fought.
func TestEngraveAfterEnd(t *testing.T) {
	w := twoArtifactWorld(t)
	gludio := w.siege(1)
	gludio.End()
	w.notes.take()
	for _, id := range []int32{501, 502} {
		gludio.Engrave(w.clan(rivals), id)
		if got := gludio.Castle().OwnerID(); got != lords {
			t.Fatalf("engraving %d after the end gave Gludio to %#x", id, got)
		}
	}
	expectLines(t, "engrave after end", w.notes.take(), nil)
	w.e.mu.Lock()
	left := len(gludio.engraved)
	w.e.mu.Unlock()
	if left != 0 {
		t.Fatalf("%d engravings recorded after the end", left)
	}
}

// TestArtifactResidence pins the residence a placed holy artifact is given
// as it spawns: it belongs to the castle that placed it, though its
// template is none of the castle's residence NPCs, while another NPC of
// the same template belongs to no castle.
func TestArtifactResidence(t *testing.T) {
	w := twoArtifactWorld(t)
	for _, id := range []int32{501, 502} {
		if c, ok := w.castles.ByArtifact(id); !ok || c.ID != 1 {
			t.Fatalf("ByArtifact(%d) = %v, %v; want Gludio", id, c, ok)
		}
		if c, ok := w.castles.ForNPC(id, 35322, 0, nil, nil); !ok || c.ID != 1 {
			t.Fatalf("ForNPC(placed artifact %d) = %v, %v; want Gludio", id, c, ok)
		}
	}
	if c, ok := w.castles.ByArtifact(503); ok {
		t.Fatalf("ByArtifact(another copy) = %v; want none", c)
	}
	if c, ok := w.castles.ForNPC(503, 35322, 0, nil, nil); ok {
		t.Fatalf("ForNPC(another copy of the artifact) = %v; want none", c)
	}
	if c, ok := w.castles.ByNPC(35322); ok {
		t.Fatalf("ByNPC(artifact template) = %v; want none", c)
	}
}

// ownerStore is a castle store running taken as a castle's new owner is
// stored; the other writes a taken castle and its siege's end make do
// nothing.
type ownerStore struct {
	castle.Store
	taken func()
}

func (s *ownerStore) UpdateOwner(context.Context, int32, int32) error {
	s.taken()
	return nil
}

func (*ownerStore) UpdateSiegeInfo(context.Context, int32, int64, bool) error { return nil }
func (*ownerStore) DeleteDoorUpgrades(context.Context, int32) error           { return nil }
func (*ownerStore) DeleteTrapUpgrades(context.Context, int32) error           { return nil }

// TestEngraveSeizesBeforeEnd pins #5142: the castle changes hands under the
// engine's lock, in the step that saw the siege under way, so an end asked
// for meanwhile decides after it, with the new owner: the clan that took
// the castle stays registered as its owner and the former owner leaves the
// siege. The seizure is told once, right behind the engraving.
func TestEngraveSeizesBeforeEnd(t *testing.T) {
	store := &ownerStore{}
	w := twoArtifactWorldStoring(t, store)
	gludio := w.siege(1)
	gludio.Engrave(w.clan(rivals), 501)
	w.notes.take()
	ended := make(chan struct{})
	store.taken = func() {
		if w.e.mu.TryLock() {
			w.e.mu.Unlock()
			t.Error("the castle changed hands without the engine's lock")
		}
		go func() {
			defer close(ended)
			gludio.End()
		}()
	}
	gludio.Engrave(w.clan(rivals), 502)
	<-ended
	expectLines(t, "engrave", w.notes.take()[:3], []string{
		"tell [Rivals,Others] 285 Rivals", "tell [Lords] 285 Rivals",
		"seized by 0x10000002 from leader 77",
	})
	if gludio.InProgress() {
		t.Fatal("the siege did not end")
	}
	if got := gludio.Castle().OwnerID(); got != rivals {
		t.Fatalf("Gludio owner = %#x, want rivals", got)
	}
	if gludio.Side(rivals) != SideOwner || gludio.Side(lords) != SideNone {
		t.Fatalf("after the end: rivals %s, lords %s; want OWNER, none", gludio.Side(rivals), gludio.Side(lords))
	}
}
