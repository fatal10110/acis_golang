package clan

import (
	"slices"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
)

// TestDissolutionAgainstSiegeRegistration pins #5145: Knights' leader asks
// for the clan's dissolution while Knights registers to attack Gludio, one
// after the other or at the same time. Exactly one of the two passes: the
// clan's dissolution is pending and it stands off the siege, refused with
// 1114, or it attacks Gludio and the dissolution is refused with 13. It
// never holds both, in memory or stored.
func TestDissolutionAgainstSiegeRegistration(t *testing.T) {
	t.Parallel()
	for _, order := range []string{"dissolution first", "registration first", "together"} {
		t.Run(order, func(t *testing.T) {
			t.Parallel()
			dissolutionAgainstRegistration(t, order)
		})
	}
}

func dissolutionAgainstRegistration(t *testing.T, order string) {
	// The dissolution is dated by time.Now and the sieges compare it with
	// their own clock, so the harness clock starts at the wall clock. The
	// siege is a week or more away whatever the day.
	w := bootSiegeClanWorld(t, nil, nil, gameservertest.WithDrivenClockStart(time.Now()))
	gludio, ok := w.srv.Sieges.Get(1)
	if !ok {
		t.Fatal("no Gludio siege")
	}
	knights, ok := w.srv.Clans.Table().Get(knightsClanID)
	if !ok {
		t.Fatal("Knights not loaded")
	}
	// The domain call skips the request's own early check, so the refusal
	// seen here is the one the sieges make under their lock.
	type registration struct {
		refusal siege.Message
		refused bool
	}
	register := func() registration {
		m, refused := gludio.RegisterAttacker(knights)
		return registration{m, refused}
	}
	dissolve := func() []int { return messages(t, w.masterCommandBy(t, w.leader, "dissolve_clan")) }
	var reg registration
	var refusals []int
	switch order {
	case "dissolution first":
		refusals = dissolve()
		reg = register()
	case "registration first":
		reg = register()
		refusals = dissolve()
	default:
		done := make(chan registration)
		go func() { done <- register() }()
		refusals = dissolve()
		reg = <-done
	}
	w.srv.Settle(t)

	dissolving := knights.Info().DissolvingExpiry != 0
	attacks := gludio.Side(knightsClanID) == siege.SideAttacker
	switch {
	case order == "dissolution first" && !dissolving:
		t.Fatalf("the dissolution was refused with %v, uncontested", refusals)
	case order == "registration first" && !attacks:
		t.Fatalf("the registration was refused with %+v, uncontested", reg.refusal)
	case dissolving == attacks:
		t.Fatalf("Knights dissolving %v and attacking %v, want exactly one", dissolving, attacks)
	}
	if dissolving {
		if !reg.refused || reg.refusal != (siege.Message{ID: siege.MsgDissolutionInProgress}) {
			t.Fatalf("registration of a dissolving clan = %+v refused %v, want %d", reg.refusal, reg.refused, siege.MsgDissolutionInProgress)
		}
		if len(refusals) != 0 {
			t.Fatalf("granted dissolution answered %v, want no message", refusals)
		}
	} else {
		if reg.refused {
			t.Fatalf("passing registration refused with %+v", reg.refusal)
		}
		if !slices.Equal(refusals, []int{msgCannotDissolveRegistered}) {
			t.Fatalf("dissolution of a registered clan answered %v, want [%d]", refusals, msgCannotDissolveRegistered)
		}
	}

	w.srv.FlushPersistence(t)
	knightsRow := ` WHERE clan_id = ` + itoa(knightsClanID)
	if stored := queryInt(t, w, `SELECT dissolving_expiry_time FROM clan_data`+knightsRow) != 0; stored != dissolving {
		t.Fatalf("stored dissolution %v, want %v", stored, dissolving)
	}
	if got, want := queryInt(t, w, `SELECT COUNT(*) FROM siege_clans`+knightsRow), map[bool]int64{true: 1}[attacks]; got != want {
		t.Fatalf("stored registrations = %d, want %d", got, want)
	}

	if dissolving {
		// The request itself refuses a dissolving clan before the sieges
		// see it.
		w.leader.Send(encodeSiegeRequest(clientpackets.OpcodeRequestJoinSiege, 1, 1, 1))
		if ids := messages(t, drainFrames(t, w.leader)); !slices.Equal(ids, []int{siege.MsgDissolutionInProgress}) {
			t.Fatalf("join request of a dissolving clan answered %v, want [%d]", ids, siege.MsgDissolutionInProgress)
		}
		if side := gludio.Side(knightsClanID); side != siege.SideNone {
			t.Fatalf("Knights stand %v after the refused request, want none", side)
		}
	}
}
