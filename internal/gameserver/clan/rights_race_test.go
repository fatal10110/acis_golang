package clan

import (
	"bytes"
	"runtime"
	"sync"
	"testing"
	"time"

	datacache "github.com/fatal10110/acis_golang/internal/gameserver/data/cache"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/rs/zerolog"
)

// The requests below check the member's right, then lock the clan to make
// their change. Each case holds that lock's readers, so the request passes
// whatever it checks first and waits, takes the right away, and lets it go.

const (
	raceTargetID = 1
	raceHomeID   = 2
	raceLeaderID = 100
	raceMemberID = 101
)

// rightsRace restores Home and Target, level 3 clans, with a member of Home
// whose rank holds the war and crest rights. Target has the lower id, so a
// request locking both locks it first.
func rightsRace(t *testing.T) (s *Service, home, target *Clan, leader, member *player.Character, writes *laneWriter) {
	t.Helper()
	table := NewTable()
	table.Restore(Snapshot{
		Clans: []Row{
			{ID: raceTargetID, Name: "Target", Level: 3, LeaderID: 200},
			{ID: raceHomeID, Name: "Home", Level: 3, LeaderID: raceLeaderID},
		},
		Members: []MemberRow{
			{ClanID: raceTargetID, Member: Member{ObjectID: 200, Name: "Foe"}},
			{ClanID: raceHomeID, Member: Member{ObjectID: raceLeaderID, Name: "Lead"}},
			{ClanID: raceHomeID, Member: Member{ObjectID: raceMemberID, Name: "Member", PowerGrade: MemberPowerGrade}},
		},
	}, time.Now(), 1)
	cfg := DefaultConfig()
	cfg.MembersForWar = 1
	writes = &laneWriter{}
	s = NewService(table, newFakeStore(), writes, &seqIDs{next: 500}, cfg, nil, zerolog.Nop())
	home, _ = table.Get(raceHomeID)
	target, _ = table.Get(raceTargetID)
	leader = inClan(raceLeaderID, "Lead", raceHomeID)
	member = inClan(raceMemberID, "Member", raceHomeID)
	if _, ok := s.SetRankPrivileges(leader, MemberPowerGrade, int32(PrivClanWar|PrivEditCrest)); !ok {
		t.Fatal("rank privileges not set")
	}
	return s, home, target, leader, member, writes
}

// awaitWriter returns once a writer waits for mu, which the caller holds for
// reading. done closing first means the request never came for the lock.
func awaitWriter(t *testing.T, mu *sync.RWMutex, done <-chan struct{}) {
	t.Helper()
	for mu.TryRLock() {
		mu.RUnlock()
		select {
		case <-done:
			t.Fatal("the request returned without waiting for the lock")
		default:
			runtime.Gosched()
		}
	}
}

func TestRightsRaceDeclareWar(t *testing.T) {
	s, home, target, leader, member, writes := rightsRace(t)
	target.mu.RLock()
	var got WarResult
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, got = s.DeclareWar(member, "Target", time.Now())
	}()
	awaitWriter(t, &target.mu, done)
	s.SetRankPrivileges(leader, MemberPowerGrade, 0)
	target.mu.RUnlock()
	<-done

	if got != WarNotAuthorized {
		t.Fatalf("DeclareWar = %d, want %d", got, WarNotAuthorized)
	}
	if home.AtWarWith(raceTargetID) {
		t.Fatal("a revoked right declared the war")
	}
	// The grant and the revocation only.
	if n := len(writes.lanes[raceHomeID]); n != 2 {
		t.Fatalf("queued %d rows, want 2", n)
	}
}

func TestRightsRaceSurrender(t *testing.T) {
	s, home, target, leader, member, writes := rightsRace(t)
	if _, got := s.DeclareWar(leader, "Target", time.Now()); got != WarDone {
		t.Fatalf("declaration = %d, want %d", got, WarDone)
	}
	target.mu.RLock()
	var got WarResult
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, got = s.Surrender(member, "Target", time.Now())
	}()
	awaitWriter(t, &target.mu, done)
	s.SetRankPrivileges(leader, MemberPowerGrade, 0)
	target.mu.RUnlock()
	<-done

	if got != WarNotAuthorized {
		t.Fatalf("Surrender = %d, want %d", got, WarNotAuthorized)
	}
	if !home.AtWarWith(raceTargetID) {
		t.Fatal("a revoked right surrendered the war")
	}
	// The grant, the declaration and the revocation only.
	if n := len(writes.lanes[raceHomeID]); n != 3 {
		t.Fatalf("queued %d rows, want 3", n)
	}
}

// revokeAsWriterWaits runs request against cl, taking the member rank's
// rights away while it waits to change the clan. The write is made under the
// read hold: no writer has the lock, and the request reads the rank under
// its own hold, after this one is released.
func revokeAsWriterWaits(t *testing.T, cl *Clan, request func()) {
	t.Helper()
	cl.mu.RLock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		request()
	}()
	awaitWriter(t, &cl.mu, done)
	cl.privileges[MemberPowerGrade] = 0
	cl.mu.RUnlock()
	<-done
}

func TestRightsRaceDeleteCrest(t *testing.T) {
	s, home, _, leader, member, _ := rightsRace(t)
	files := datacache.NewCrestsIn(t.TempDir())
	if got := uploadCrest(t, s, leader, bytes.Repeat([]byte{0x02}, 256), files); got != CrestRegistered {
		t.Fatalf("upload = %v, want CrestRegistered", got)
	}
	crestID := home.Info().CrestID

	var got CrestResult
	revokeAsWriterWaits(t, home, func() {
		_, got, _ = s.SetCrest(member, datacache.PledgeCrest, nil, files, time.Now())
	})

	if got != CrestNotAuthorized {
		t.Fatalf("delete = %v, want CrestNotAuthorized", got)
	}
	if home.Info().CrestID != crestID || !files.Has(datacache.PledgeCrest, int(crestID)) {
		t.Fatal("a revoked right deleted the crest")
	}
}

func TestRightsRaceCommitCrest(t *testing.T) {
	s, home, _, _, member, writes := rightsRace(t)
	files := datacache.NewCrestsIn(t.TempDir())
	_, pending, up := s.SetCrest(member, datacache.PledgeCrest, bytes.Repeat([]byte{0x02}, 256), files, time.Now())
	if pending != CrestPending || !s.StoreCrest(up, files) {
		t.Fatalf("upload = %v, want an accepted and stored image", pending)
	}

	var got CrestResult
	revokeAsWriterWaits(t, home, func() {
		_, got = s.CommitCrest(member, up, files, time.Now())
	})
	writes.drain()

	if got != CrestNotAuthorized {
		t.Fatalf("commit = %v, want CrestNotAuthorized", got)
	}
	if home.Info().CrestID != 0 || files.Has(datacache.PledgeCrest, int(up.ID)) {
		t.Fatalf("crest id %d, want none and the refused image removed", home.Info().CrestID)
	}
}
