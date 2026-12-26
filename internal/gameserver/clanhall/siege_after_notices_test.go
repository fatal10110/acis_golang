package clanhall

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	hallmodel "github.com/fatal10110/acis_golang/internal/gameserver/model/residence/clanhall"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
)

// heldNotifier logs the notices to clans; its players take them only when
// the test calls the functions WhenHeard left in waits.
type heldNotifier struct {
	SiegeNotifier
	log   *[]string
	waits []func()
}

func (n *heldNotifier) GuardDoors([]string, door.Siege)       {}
func (n *heldNotifier) TellClans([]*clan.Clan, siege.Message) { *n.log = append(*n.log, "told") }
func (n *heldNotifier) WhenHeard(then func())                 { n.waits = append(n.waits, then) }

// TestAfterNoticesKeepsTheRestsInOrder has the players of a script's start
// slow to take its notice. An end decided meanwhile runs at once, and what
// it leaves for later runs behind the rest of the start, each rest once its
// own notices are heard.
func TestAfterNoticesKeepsTheRestsInOrder(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 10, 5, 12, 0, 0, 0, time.UTC)
	h, err := hallmodel.NewHall(hallmodel.HallAttrs{
		ID: int(RainbowSprings), Alias: "hall", Name: "Hall", Description: "Hall", Town: "Town",
		Siegable: true, SiegeLength: time.Hour.Milliseconds(), ScheduleConfig: []int{7, 0, 0, 12, 0},
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := hallmodel.NewTable([]*hallmodel.Hall{h})
	if err != nil {
		t.Fatal(err)
	}
	hs := NewHalls(data, clan.NewTable(), nil, &laneStore{rows: []HallRow{{ID: RainbowSprings, EndDate: start.AddDate(0, 0, 7).UnixMilli()}}, bidAt: map[int32]int32{}}, nil, zerolog.Nop())
	if err := hs.Restore(context.Background(), start); err != nil {
		t.Fatal(err)
	}
	loop := sim.NewInline(start)
	hs.Start(loop.NewQueue("clanhalls"), refusingBank{}, nil, nil)

	var log []string
	add := func(what string) func() { return func() { log = append(log, what) } }
	s, ok := hs.BindSiege(RainbowSprings, SiegeScript{End: func(b SiegeBase) {
		add("end")()
		b.Siege().TellClans(nil, siege.Message{})
		b.Siege().AfterNotices(add("rest of the end"))
	}})
	if !ok {
		t.Fatal("the hall takes no script")
	}
	n := &heldNotifier{log: &log}
	hs.RunSieges(DefaultSiegeConfig(), n, nil)
	loop.Advance(0)

	expect := func(when string, want ...string) {
		t.Helper()
		loop.Advance(0)
		if !slices.Equal(log, want) {
			t.Fatalf("%s: %q, want %q", when, log, want)
		}
	}
	hear := func() {
		t.Helper()
		if len(n.waits) != 1 {
			t.Fatalf("%d waits, want one", len(n.waits))
		}
		then := n.waits[0]
		n.waits = nil
		then()
	}
	s.SetStatus(siege.StatusInProgress)
	s.TellClans(nil, siege.Message{})
	s.AfterNotices(add("rest of the start"))
	expect("before the start is heard", "told")
	s.End()
	expect("the end meanwhile", "told", "end")
	hear()
	expect("the start heard", "told", "end", "rest of the start", "told")
	hear()
	expect("the end heard", "told", "end", "rest of the start", "told", "rest of the end")
}
