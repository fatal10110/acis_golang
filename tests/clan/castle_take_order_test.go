package clan

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/rs/zerolog"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/door"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/spawn"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Reference: Castle.engrave tells both sides CLAN_S1_ENGRAVED_RULER, then
// setOwner refreshes the clan header and plays Siege_Victory, then
// Siege.midVictory despawns and spawns the guards, tells the attackers
// TEMPORARY_ALLIANCE_DISSOLVED, drops the former defenders' headquarters,
// stands the gates again, turns the towers and updates the siege states.
// All of it runs on the thread the cast lands on, so each player sees the
// steps in that order.

// takeGuardID is the guard template of the castle take world.
const takeGuardID = 35071

// takeSpawnlist is the owner's guard maker of Gludio, its guard standing 200
// north of the artifact.
func takeSpawnlist(t *testing.T) *spawn.Table {
	t.Helper()
	a := gludioArtifact
	dir := t.TempDir()
	list := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<list>
	<territory name="gludio_siege" minZ="-3000" maxZ="-2000"><node x="%[1]d" y="%[3]d"/><node x="%[2]d" y="%[3]d"/><node x="%[2]d" y="%[4]d"/><node x="%[1]d" y="%[4]d"/></territory>
	<npcmaker name="gludio_owner_guards" territory="gludio_siege" spawnTime="pc_siege_warfare_start(1)" maximumNpcs="1">
		<ai type="default_maker"/>
		<npc id="%[5]d" pos="%[6]d;%[7]d;%[8]d;0" total="1" respawn="3hour"/>
	</npcmaker>
</list>`, a.X-500, a.X+500, a.Y-500, a.Y+500, takeGuardID, a.X, a.Y+200, a.Z)
	if err := os.WriteFile(filepath.Join(dir, "guards.xml"), []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	makers, err := gamexml.LoadSpawnlist(dir, zerolog.Nop(), 1)
	if err != nil {
		t.Fatalf("load spawn list: %v", err)
	}
	return makers
}

// bootTake boots engraveWorld with everything a castle take changes in
// sight of both players: a guard of the owner's makers, the outer gate, a
// headquarters of Rivals and the two flame towers castles.xml places by the
// artifact. The lord stands by the artifact too, off the battlefield, so
// the take does not throw it off. The siege runs and both players are in
// the world, their frames drained.
func bootTake(t *testing.T) (*clanWorld, *siege.Siege, int32) {
	t.Helper()
	a := gludioArtifact
	ground := func() zone.Form {
		f, err := zone.NewCuboid(a.X-100, a.X+100, a.Y-100, a.Y+100, -10_000, 10_000)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	zones := zone.NewIndex()
	field := zone.NewSiege(11, ground())
	field.ResidenceID = 1
	zones.Add(field)
	zones.Add(zone.NewPrayer(12, ground()))

	gate := gludioDoor(gludioGateID, "gludio_castle_outter_001", door.KindDoor, 0)
	for i := range gate.Coordinates {
		gate.Coordinates[i].X += a.X - gate.Position.X
		gate.Coordinates[i].Y += a.Y - 200 - gate.Position.Y
	}
	gate.Position = location.Location{X: a.X, Y: a.Y - 200, Z: a.Z}

	working := func(id int, kind string) *npc.Template {
		return &npc.Template{
			ID: id, TemplateID: id, Type: kind, Name: kind, Level: 20, HPMax: 342, MPMax: 213,
			CollisionRadius: 13, CollisionHeight: 54, CanBeAttacked: true,
		}
	}
	w := engraveWorldSeeded(t,
		[]string{`UPDATE characters SET x = ` + itoa(int32(a.X+150)) + `, y = ` + itoa(int32(a.Y)) + `, z = ` + itoa(int32(a.Z)) +
			` WHERE obj_Id = ` + itoa(rivalLeaderID)},
		gameservertest.WithZones(zones),
		gameservertest.WithDoors(gate),
		gameservertest.WithNPCs(npc.NewTable([]*npc.Template{
			artifactTemplate(),
			working(npc.LifeTowerWorkingNpcID, "LifeTower"),
			working(npc.FlameTowerWorkingNpcID, "FlameTower"),
			{
				ID: takeGuardID, TemplateID: takeGuardID, Type: "SiegeGuard", Name: "Guard", Level: 50,
				HPMax: 2000, AtkSpd: 253, CON: 43, CollisionRadius: 8, CollisionHeight: 24, CorpseTime: 7,
			},
		})),
		gameservertest.WithNpcSpawns(takeSpawnlist(t)),
	)
	gludio, artifactID := gludioSiege(t, w)
	gludio.Start()
	flag := w.srv.SpawnFolkNPCAt(t, npc.SiegeFlagTemplate("Rivals", false), location.Location{X: a.X - 200, Y: a.Y, Z: a.Z})
	rivals, ok := w.srv.Clans.Table().Get(rivalsClanID)
	if !ok || !flag.StandFor(rivals) {
		t.Fatal("the headquarters did not stand for Rivals")
	}
	startInWorld(t, w.leader)
	startInWorld(t, w.member)
	drainFrames(t, w.leader)
	drainFrames(t, w.member)
	return w, gludio, artifactID
}

// takeSteps names each frame of frames after what it shows of a castle
// take, objects naming the guard, headquarters and towers. A step shown
// twice in a row, as a guard's spawn is, counts once.
func takeSteps(t *testing.T, w *clanWorld, frames [][]byte, objects map[int32]string) []string {
	t.Helper()
	gate := gateObject(t, w, gludioGateID).ObjectID()
	var out []string
	for _, f := range frames {
		step := fmt.Sprintf("%#x", f[0])
		switch f[0] {
		case serverpackets.OpcodeMagicSkillLaunched:
			step = "seal lands"
		case serverpackets.OpcodeSystemMessage:
			id, _ := sysMsg(t, f)
			step = fmt.Sprintf("message %d", id)
		case serverpackets.OpcodePledgeShowInfoUpdate:
			step = "clan header"
		case serverpackets.OpcodePlaySound:
			step = "music"
		case serverpackets.OpcodeRelationChanged:
			step = "relation"
		case serverpackets.OpcodeUserInfo:
			step = "user info"
		case serverpackets.OpcodeDeleteObject:
			id := wire.NewReader(f[1:]).ReadInt32()
			if name, ok := objects[id]; ok {
				step = name + " leaves"
			}
		case serverpackets.OpcodeNPCInfo:
			r := wire.NewReader(f[1:])
			r.ReadInt32()
			step = fmt.Sprintf("npc %d", r.ReadInt32()-1_000_000)
		case serverpackets.OpcodeServerObjectInfo:
			step = objects[wire.NewReader(f[1:]).ReadInt32()] + " falls dead"
		case serverpackets.OpcodeDoorStatusUpdate:
			if id := wire.NewReader(f[1:]).ReadInt32(); id == gate {
				step = "gate"
			}
		}
		out = append(out, step)
	}
	return slices.Compact(out)
}

// TestCastleTakeOrder has the founder's Seal of Ruler take Gludio Castle in
// sight of a guard, the outer gate, the lord's headquarters and two flame
// towers. The founder hears the engraving, sees its clan header and hears
// the victory music before the guards change, then hears the alliance end
// before the headquarters, the gate and the towers change; its new siege
// state comes last. The lord, on a queue of its own, sees the same steps in
// the same order, less what only Knights and the attackers are told. The
// former defenders take their siege state first, so the founder sees the
// lord's relation before its own UserInfo.
func TestCastleTakeOrder(t *testing.T) {
	t.Parallel()
	w, gludio, artifactID := bootTake(t)
	objects := map[int32]string{}
	for _, obj := range w.srv.State.Objects() {
		switch o := obj.(type) {
		case *npc.Hostile:
			objects[o.ObjectID()] = "guard"
		case *npc.Folk:
			switch {
			case o.SiegeFlag():
				objects[o.ObjectID()] = "headquarters"
			case o.Tower():
				objects[o.ObjectID()] = "tower"
			}
		}
	}

	w.leader.Send(encodeAction(artifactID, w.at))
	drainFrames(t, w.leader)
	w.leader.Send(encodeRequestMagicSkillUse(sealOfRulerID))
	if _, ok := firstOpcode(drainFrames(t, w.leader), serverpackets.OpcodeMagicSkillUse); !ok {
		t.Fatal("Seal of Ruler did not start")
	}
	drainFrames(t, w.member)
	w.srv.Advance(t, 181*time.Second)
	if got := gludio.Castle().OwnerID(); got != knightsClanID {
		t.Fatalf("Gludio owner = %#x, want Knights", got)
	}

	guards := []string{"guard leaves", fmt.Sprintf("npc %d", takeGuardID)}
	grounds := []string{
		"headquarters leaves", "gate",
		"tower leaves", "tower falls dead", "tower leaves", "tower falls dead",
	}
	engraved := fmt.Sprintf("message %d", siege.MsgClanEngravedRuler)
	for _, tc := range []struct {
		who  string
		got  []string
		want []string
	}{
		{"the founder", takeSteps(t, w, drainFrames(t, w.leader), objects), slices.Concat(
			[]string{"seal lands", engraved, "clan header", "music"}, guards,
			[]string{fmt.Sprintf("message %d", siege.MsgTemporaryAllianceDissolved)}, grounds, []string{"relation", "user info"},
		)},
		{"the lord", takeSteps(t, w, drainFrames(t, w.member), objects), slices.Concat(
			[]string{"seal lands", engraved}, guards, grounds, []string{"user info", "relation"},
		)},
	} {
		if !slices.Equal(tc.got, tc.want) {
			t.Errorf("%s saw\n%q\nwant\n%q", tc.who, tc.got, tc.want)
		}
	}
}
