package npcs

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/rs/zerolog"

	gamexml "github.com/fatal10110/acis_golang/internal/gameserver/data/xml"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	modelskill "github.com/fatal10110/acis_golang/internal/gameserver/model/skill"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
)

const (
	knownTypeID   = 21001
	unknownTypeID = 21002
)

// An NPC type naming no instance kind fails neither the template load nor the
// boot: the template keeps the type as spelled, and only the spawn of an NPC
// of it is skipped.
func TestUnknownNPCTypeSkipsOnlyItsSpawn(t *testing.T) {
	t.Parallel()

	npcDir := t.TempDir()
	body := "<list>"
	for id, typ := range map[int]string{knownTypeID: "Monster", unknownTypeID: "NotAType"} {
		body += fmt.Sprintf(`<npc id="%d" name="Wolf"><set name="type" val="%s"/><set name="hp" val="100"/>`+
			`<set name="radius" val="1"/><set name="height" val="1"/><set name="pAtk" val="1"/><set name="mAtk" val="1"/>`+
			`<set name="pDef" val="1"/><set name="mDef" val="1"/><set name="baseDamageRange" val="0;0;1;1"/></npc>`, id, typ)
	}
	if err := os.WriteFile(filepath.Join(npcDir, "npcs.xml"), []byte(body+"</list>"), 0o644); err != nil {
		t.Fatalf("write npcs: %v", err)
	}
	templates, err := gamexml.LoadNPCTemplates(npcDir, nil, modelskill.NewTable(nil), zerolog.Nop())
	if err != nil {
		t.Fatalf("load npcs: %v", err)
	}
	unknown, ok := templates.Get(unknownTypeID)
	if !ok || unknown.Type != "NotAType" || unknown.Kind() != npc.KindUnknown {
		t.Fatalf("template %d = %+v, want its type kept and no kind", unknownTypeID, unknown)
	}

	spawnDir := t.TempDir()
	// The unknown NPC's maker comes first: skipping it must not stop the boot
	// from spawning the next one.
	spawnlist := fmt.Sprintf(`<list>
	<territory name="field" minZ="0" maxZ="100"><node x="0" y="0"/><node x="400" y="0"/><node x="400" y="400"/><node x="0" y="400"/></territory>
	<npcmaker name="unknown_m" territory="field" maximumNpcs="1"><npc id="%d" total="1" pos="40;20;30;0" respawn="60sec"/></npcmaker>
	<npcmaker name="known_m" territory="field" maximumNpcs="1"><npc id="%d" total="1" pos="50;20;30;0" respawn="60sec"/></npcmaker>
</list>`, unknownTypeID, knownTypeID)
	if err := os.WriteFile(filepath.Join(spawnDir, "makers.xml"), []byte(spawnlist), 0o644); err != nil {
		t.Fatalf("write spawnlist: %v", err)
	}
	makers, err := gamexml.LoadSpawnlist(spawnDir, zerolog.Nop(), 1)
	if err != nil {
		t.Fatalf("load spawnlist: %v", err)
	}

	srv := gameservertest.Boot(t,
		gameservertest.WithCharacter("Talker", playerLevel, 0), gameservertest.WithWantChars(1),
		gameservertest.WithNPCs(templates),
		gameservertest.WithNpcSpawns(makers),
	)
	srv.Client.Send(clientwire.RequestGameStart(0))
	srv.Client.Read() // SSQInfo
	srv.Client.Read() // CharSelected
	burst := enterWorld(t, srv, srv.Client)

	if got, want := shown(burst), []int{knownTypeID}; !slices.Equal(got, want) {
		t.Fatalf("NPCs shown at enter world = %v, want %v", got, want)
	}
	for _, obj := range srv.State.Objects() {
		if h, ok := obj.(*npc.Hostile); ok && h.Instance.Template.ID == unknownTypeID {
			t.Fatalf("npc %d of an unknown type is in the world", unknownTypeID)
		}
	}
}
