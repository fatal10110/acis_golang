package clan

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rs/zerolog"

	"github.com/fatal10110/acis_golang/internal/gameserver/clanhall"
	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Reference: ClanHallSiege.prepareSiege throws the players off the hall's
// grounds, then announces the registrations' end. startSiege stands the
// doors again, turns the battlefield on, gives each attacker its siege state
// and broadcasts its user info, then spawns the hall's NPCs. endSiege
// announces the result and the end, turns the battlefield off, stands the
// doors again, takes each clan's flag and broadcasts its members' user info,
// clan by clan, updates the pvp flag of the players on the battlefield and
// takes the NPCs away last. Each runs on one thread, so every player sees
// that order.

// orderDefenderID is the NPC the hall's script spawns for its siege.
const orderDefenderID = 21601

// orderSpawnlist is Devastated Castle's defender maker, its NPC standing
// beside the spawn point.
func orderSpawnlist(t *testing.T) *spawn.Table {
	t.Helper()
	dir := t.TempDir()
	const list = `<?xml version="1.0" encoding="utf-8"?>
<list>
	<territory name="devastated_field" minZ="0" maxZ="100"><node x="0" y="0"/><node x="400" y="0"/><node x="400" y="400"/><node x="0" y="400"/></territory>
	<npcmaker name="devastated_defenders" territory="devastated_field" maximumNpcs="1" spawnTime="agit_defend_warfare_start(34)">
		<ai type="default_maker"/>
		<npc id="21601" total="1" pos="160;20;30;400" respawn="60sec"/>
	</npcmaker>
</list>`
	if err := os.WriteFile(filepath.Join(dir, "devastated.xml"), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	makers, err := gamexml.LoadSpawnlist(dir, zerolog.Nop(), 1)
	if err != nil {
		t.Fatalf("load spawn list: %v", err)
	}
	return makers
}

// TestHallSiegeShowsItsStepsInOrder has the Attacker, of Besiegers, and the
// Rival, of Rivals, attack Devastated Castle in sight of its gate, both
// clans' headquarters and the NPC its script spawns. Each hears the
// battlefield turn on and sees the siege states before the NPC comes. At the
// end each hears the result and that it left the battlefield before the gate
// changes, sees a headquarters leave right before the siege states of its
// clan, and the NPC leave last.
func TestHallSiegeShowsItsStepsInOrder(t *testing.T) {
	t.Parallel()
	const spawnTime = "agit_defend_warfare_start"
	var w *hallSiegeWorld
	w = bootHallSiege(t, hallSiegeSetup{
		unbound: true,
		seed: []string{
			`INSERT INTO clan_data (clan_id, clan_name, clan_level, leader_id)
				VALUES (` + itoa(rivalsClanID) + `, 'Rivals', 5, ` + itoa(rivalLeaderID) + `)`,
			`UPDATE characters SET clanid = ` + itoa(rivalsClanID) + ` WHERE obj_Id = ` + itoa(rivalLeaderID),
		},
		extra: []gameservertest.Option{
			seedRival(t),
			gameservertest.WithHallSiegeScript(devastatedCastle, clanhall.SiegeScript{
				SpawnNPCs:   func() { w.srv.NpcSpawns.StartSpawnTime(spawnTime, "34") },
				UnspawnNPCs: func() { w.srv.NpcSpawns.StopSpawnTime(spawnTime, "34") },
			}),
			gameservertest.WithNPCs(npc.NewTable([]*npc.Template{{
				ID: orderDefenderID, TemplateID: orderDefenderID, Type: "Monster", Name: "Defender", Level: 1,
				HPMax: 100, AtkSpd: 253, CON: 43, CollisionRadius: 8, CollisionHeight: 24, CorpseTime: 7,
			}})),
			gameservertest.WithNpcSpawns(orderSpawnlist(t)),
		},
	})
	rival := w.srv.DialClient(t, "player2", 1)
	startInWorld(t, rival)
	objects := map[int32]string{w.objID: "Attacker", rivalLeaderID: "Rival"}
	for i, id := range []int32{besiegersClanID, rivalsClanID} {
		cl, ok := w.srv.Clans.Table().Get(id)
		if !ok || !w.siege.AddAttacker(id) {
			t.Fatalf("%#x does not attack the hall", id)
		}
		flag := w.srv.SpawnFolkNPCAt(t, npc.SiegeFlagTemplate(cl.Name(), false), location.Location{X: w.at.X - 100, Y: w.at.Y + 50*i, Z: w.at.Z})
		if !flag.StandFor(cl) {
			t.Fatalf("no headquarters for %s", cl.Name())
		}
		objects[flag.ObjectID()] = cl.Name() + "' headquarters"
	}
	drainFrames(t, w.c)
	drainFrames(t, rival)

	message := func(id int32) string { return fmt.Sprintf("message %d", id) }
	check := func(step, who string, got []string, wants ...[]string) {
		t.Helper()
		if !slices.ContainsFunc(wants, func(want []string) bool { return slices.Equal(got, want) }) {
			t.Errorf("%s: %s saw\n%q\nwant\n%q", step, who, got, wants)
		}
	}
	w.siege.Instant()
	w.srv.Advance(t, 0)
	attacker, other := drainFrames(t, w.c), drainFrames(t, rival)
	for _, obj := range w.srv.State.Objects() {
		if h, ok := obj.(*npc.Hostile); ok {
			objects[h.ObjectID()] = "defender"
		}
	}
	// The hall freed at the close shuts its gate; the start stands it again.
	started := []string{
		"gate", message(siege.MsgRegistrationTermEnded),
		"gate", message(serverpackets.SystemMessageEnteredCombatZone),
	}
	check("start", "the Attacker", hallSteps(t, attacker, objects), slices.Concat(started,
		[]string{"own user info", "info of Rival", "relation of Rival", "defender comes"}))
	check("start", "the Rival", hallSteps(t, other, objects), slices.Concat(started,
		[]string{"info of Attacker", "relation of Attacker", "own user info", "defender comes"}))

	w.siege.End()
	w.srv.Advance(t, 0)
	attacker, other = drainFrames(t, w.c), drainFrames(t, rival)
	ended := []string{
		message(siege.MsgSiegeDraw), message(clanhall.MsgSiegeFinished),
		message(serverpackets.SystemMessageLeftCombatZone), "gate", "Besiegers' headquarters leaves",
	}
	// The pvp flags come before the NPC leaves, the two players' in either
	// order: one of them shows what the siege states just did and counts
	// once with it when it comes first.
	states := slices.Concat(ended, []string{"own user info", "Rivals' headquarters leaves", "info of Rival", "relation of Rival"})
	check("end", "the Attacker", hallSteps(t, attacker, objects),
		slices.Concat(states, []string{"own user info", "relation of Rival", "defender leaves"}),
		slices.Concat(states, []string{"own user info", "defender leaves"}))
	states = slices.Concat(ended, []string{"info of Attacker", "relation of Attacker", "Rivals' headquarters leaves", "own user info"})
	check("end", "the Rival", hallSteps(t, other, objects),
		slices.Concat(states, []string{"relation of Attacker", "own user info", "defender leaves"}),
		slices.Concat(states, []string{"relation of Attacker", "defender leaves"}))
}

// TestHallSiegeCloseBanishesBeforeItsNotice has the Attacker stand in
// Devastated Castle's grounds as the siege's registrations close: it is
// thrown out before it hears they ended.
func TestHallSiegeCloseBanishesBeforeItsNotice(t *testing.T) {
	t.Parallel()
	w := bootHallSiege(t, hallSiegeSetup{groundsOverSpawn: true})
	w.siege.AddAttacker(besiegersClanID)
	w.siege.Instant()
	w.srv.Advance(t, 0)
	frames := drainFrames(t, w.c)
	banished := slices.IndexFunc(frames, func(f []byte) bool { return f[0] == serverpackets.OpcodeTeleportToLocation })
	told := slices.IndexFunc(frames, func(f []byte) bool {
		if f[0] != serverpackets.OpcodeSystemMessage {
			return false
		}
		id, _ := sysMsg(t, f)
		return id == int(siege.MsgRegistrationTermEnded)
	})
	if banished < 0 || told < banished {
		t.Fatalf("teleport at %d, notice at %d of %x; want the teleport first", banished, told, opcodes(frames))
	}
}

// hallSteps names each frame of frames after what it shows of a hall siege's
// step, objects naming the players, the headquarters and the NPC. A step
// shown twice in a row counts once.
func hallSteps(t *testing.T, frames [][]byte, objects map[int32]string) []string {
	t.Helper()
	var out []string
	for _, f := range frames {
		r := wire.NewReader(f[1:])
		step := fmt.Sprintf("%#x", f[0])
		switch f[0] {
		case serverpackets.OpcodeSystemMessage:
			id, _ := sysMsg(t, f)
			step = fmt.Sprintf("message %d", id)
		case serverpackets.OpcodeDoorStatusUpdate:
			step = "gate"
		case serverpackets.OpcodeUserInfo:
			step = "own user info"
		case serverpackets.OpcodeCharInfo:
			for range 4 { // position, boat
				r.ReadInt32()
			}
			step = "info of " + objects[r.ReadInt32()]
		case serverpackets.OpcodeRelationChanged:
			step = "relation of " + objects[r.ReadInt32()]
		case serverpackets.OpcodeNPCInfo:
			step = objects[r.ReadInt32()] + " comes"
		case serverpackets.OpcodeDeleteObject:
			step = objects[r.ReadInt32()] + " leaves"
		}
		out = append(out, step)
	}
	return slices.Compact(out)
}
