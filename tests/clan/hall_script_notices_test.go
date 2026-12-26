package clan

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/script"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Reference: the hall scripts running siege steps of their own.
// RainbowSpringsChateau.siegeStart tells the chosen clans the game began,
// then calls spawnNpcs, whose caretaker tells the players around it last;
// siegeEnd tells them of the draw, then sends the maker onSiegeEnd and stops
// the arenas' spawn time. The delayed step of FlagWar.startSiege teleports
// the players of its grounds, then spawns the warriors. Each runs on one
// thread, so every player sees that order.

// besiegersAtFlag has Besiegers registered under the yellow flag, none of
// its members with it.
var besiegersAtFlag = "INSERT INTO clanhall_flagwar_attackers VALUES (35, 35424, 0, " + strconv.Itoa(int(besiegersClanID)) + ")"

// startAtFlags starts the flag war and stands the Attacker in the hall's
// grounds beside the yellow flag before the tryouts begin.
func (w *flagWarWorld) startAtFlags(t *testing.T) {
	t.Helper()
	if !w.siege.Instant() {
		t.Fatal("no script runs the Bandit Stronghold's siege")
	}
	w.srv.Advance(t, 0)
	at := banditFlagPoint[1]
	w.srv.RunScript(t, w.objID, banditScriptName, func(_ *script.Script, p *script.Player) {
		p.TeleportTo(script.Loc{X: at.X + 50, Y: at.Y, Z: at.Z}, 0)
	})
	w.appear(t)
	w.srv.Advance(t, 299*time.Second)
	drainFrames(t, w.c)
}

// appear ends the Attacker's teleport.
func (w *flagWarWorld) appear(t *testing.T) {
	t.Helper()
	w.srv.Settle(t)
	w.c.Send(wire.NewPacketWriter(clientpackets.OpcodeAppearing).Bytes())
	w.srv.Settle(t)
}

// TestFlagWarTryoutsTeleportBeforeTheWarriors has the Attacker stand in the
// Bandit Stronghold's grounds beside a flag as the tryouts begin: not
// registered it is thrown out, of the owner it is gathered. Either way it
// is teleported before any warrior comes.
func TestFlagWarTryoutsTeleportBeforeTheWarriors(t *testing.T) {
	t.Parallel()
	besiegers, holders := strconv.Itoa(int(besiegersClanID)), strconv.Itoa(int(holdersClanID))
	for name, tc := range map[string]struct {
		seed []string
		// warriors stand once the tryouts began.
		warriors int
		// seen is set when a warrior stands in sight of where it lands.
		seen bool
	}{
		"thrown out": {seed: []string{besiegersAtFlag}, warriors: 5},
		"owner": {seed: []string{
			"UPDATE clanhall SET ownerId = " + besiegers + " WHERE id = 35",
			"INSERT INTO clanhall_flagwar_attackers VALUES (35, 35423, 0, " + holders + ")",
		}, warriors: 5, seen: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := bootFlagWar(t, flagWarSetup{groundsAtFlags: true, seed: tc.seed})
			w.startAtFlags(t)
			w.srv.Advance(t, time.Second)
			w.appear(t)
			frames := drainFrames(t, w.c)

			w.wantStanding(t, "the tryouts", map[int]int{ally2ID: tc.warriors}, ally1ID, ally2ID, ally3ID)
			var ids []int32
			for _, h := range w.warriors(ally2ID) {
				ids = append(ids, h.ObjectID())
			}
			teleported := slices.IndexFunc(frames, func(f []byte) bool {
				return f[0] == serverpackets.OpcodeTeleportToLocation && wire.NewReader(f[1:]).ReadInt32() == w.objID
			})
			came := slices.IndexFunc(frames, func(f []byte) bool {
				return f[0] == serverpackets.OpcodeNPCInfo && slices.Contains(ids, wire.NewReader(f[1:]).ReadInt32())
			})
			if teleported < 0 || came >= 0 && came < teleported || tc.seen && came < 0 {
				t.Fatalf("teleport at %d, first warrior at %d of %x; want the teleport first", teleported, came, opcodes(frames))
			}
		})
	}
}

// TestFlagWarEndBeforeTheWarriorsStand ends the Bandit Stronghold's siege
// from the Attacker's queue while the tryouts still wait for it to take its
// teleport: the siege is over, no warrior, flag or teleporter stands, no
// clan keeps a restart point, and the tryouts' own end does not come later.
func TestFlagWarEndBeforeTheWarriorsStand(t *testing.T) {
	t.Parallel()
	var w *flagWarWorld
	var armed, inProgress bool
	w = bootFlagWar(t, flagWarSetup{groundsAtFlags: true, seed: []string{besiegersAtFlag}, rand: func(int) int {
		// The tryouts draw where to throw the Attacker out: the end runs
		// on its queue right after them, ahead of its teleport.
		if armed {
			armed = false
			w.srv.PlayerQueue(t, w.objID).Post(func() {
				inProgress = w.siege.InProgress()
				w.siege.End()
			})
		}
		return 0
	}})
	w.startAtFlags(t)
	armed = true
	w.srv.Advance(t, time.Second)
	if armed || !inProgress {
		t.Fatalf("the end did not come during the tryouts' wait: armed %v, siege under way %v", armed, inProgress)
	}
	over := func(when string) {
		t.Helper()
		if !w.siege.Registering() || w.field.Active() {
			t.Fatalf("%s: registering %v, battlefield %v", when, w.siege.Registering(), w.field.Active())
		}
		w.wantStanding(t, when, map[int]int{}, append(slices.Clone(flagWarIDs), teleporterIDs...)...)
		if at, ok := w.restartPoint(t, besiegersClanID); ok {
			t.Fatalf("%s: Besiegers restarts at %v", when, at)
		}
	}
	over("after the end")
	next := w.siege.Date()
	w.srv.Advance(t, 21*time.Minute)
	over("past the tryouts' length")
	if got := w.siege.Date(); got != next {
		t.Fatalf("next siege date moved from %d to %d: the siege ended twice", next, got)
	}
}

// TestRainbowSpringsTellsBeforeItsNPCs has the Attacker, of Springers, see a
// game start and run out of time: it hears the game began before the arenas
// fill, the caretaker's notice last, and of the draw before the cleaners
// come and the arenas empty.
func TestRainbowSpringsTellsBeforeItsNPCs(t *testing.T) {
	t.Parallel()
	w := bootRainbow(t, rainbowSetup{date: 2 * time.Hour, decrees: map[int32]int{springersClanID: 9, bathersClanID: 5}})
	date := w.siege.Date()
	w.advanceTo(t, date)
	w.srv.Advance(t, 0)
	start := date + time.Hour.Milliseconds()
	w.advanceTo(t, start-1)
	drainFrames(t, w.c)

	objects := map[int32]string{}
	// What else an NPC shows as it comes is left out.
	saw := func() []string {
		steps := slices.DeleteFunc(hallSteps(t, drainFrames(t, w.c), objects), func(s string) bool { return strings.HasPrefix(s, "0x") })
		return slices.Compact(steps)
	}
	name := func(id int, what string) {
		for _, n := range w.npcsOf(id) {
			objects[n.ObjectID()] = what
		}
	}
	w.advanceTo(t, start)
	w.srv.Advance(t, 0)
	name(rainbowGourd, "gourd")
	name(rainbowGourd2, "gourd")
	if got, want := saw(), []string{"message 844", "gourd comes", "message 844"}; !slices.Equal(got, want) {
		t.Errorf("start: the Attacker saw %q, want %q", got, want)
	}

	end := start + (58 * time.Minute).Milliseconds()
	w.advanceTo(t, end-1)
	drainFrames(t, w.c)
	w.advanceTo(t, end)
	name(rainbowCleaner, "cleaner")
	if got, want := saw(), []string{"message 856", "cleaner comes", "gourd leaves"}; !slices.Equal(got, want) {
		t.Errorf("end: the Attacker saw %q, want %q", got, want)
	}
}
