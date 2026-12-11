package xml

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/rs/zerolog"
)

// TestSkillFileStopsAtMalformedSkill covers #3088, #3265 and #3270's file
// granularity. DocumentSkill.parseDocument (DocumentSkill.java:84-108) does
// not catch what parseSkill throws, so DocumentBase.parse
// (DocumentBase.java:81-101) logs "Error loading file" and stops: the failing
// skill and every later one in its file are not loaded, the earlier ones are.
// Each case puts the failure in skill 2 between a valid skill 1 and a valid
// skill 3.
func TestSkillFileStopsAtMalformedSkill(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, open, body string
	}{
		// parseSkill: Integer.parseInt and array sizes.
		{name: "malformed id", open: `<skill id="2x" name="b" levels="1">`},
		{name: "malformed levels", open: `<skill id="2" name="b" levels="one">`},
		{name: "negative levels", open: `<skill id="2" name="b" levels="-1">`},
		{name: "levels beyond int32", open: `<skill id="2" name="b" levels="4294967296">`},
		{name: "malformed enchantLevels1", open: `<skill id="2" name="b" levels="1" enchantLevels1="x">`},
		{name: "empty enchantLevels2", open: `<skill id="2" name="b" levels="1" enchantLevels2="">`},
		{name: "negative enchantLevels1", open: `<skill id="2" name="b" levels="1" enchantLevels1="-2">`},
		{name: "missing name", open: `<skill id="2" levels="1">`},
		// parseTable.
		{name: "table name without '#'", body: `<table name="mp">1</table>`},
		// parse*Condition: values decoded while the condition loads.
		{name: "malformed condition integer", body: `<cond><player level="oops"/></cond>`},
		{name: "malformed msgId", body: `<cond msgId="oops"><player level="1"/></cond>`},
		{name: "one-part hp_min_max", body: `<cond><target hp_min_max="30"/></cond>`},
		{name: "malformed clanHall entry", body: `<cond><player clanHall="21, x"/></cond>`},
		{name: "battle_force beyond a byte", body: `<cond><player battle_force="200"/></cond>`},
		{name: "unknown race", body: `<cond><player race="GIANT"/></cond>`},
		{name: "unknown skill condition stat", body: `<cond><skill stat="bogus"/></cond>`},
		{name: "skill condition without stat", body: `<cond><skill/></cond>`},
		{name: "insidePoly without zone", body: `<cond><player insidePoly="true"/></cond>`},
		{name: "insidePoly zone without maxZ", body: `<cond><player insidePoly="true"> <zone minZ="0"><node x="0" y="0"/></zone></player></cond>`},
		{name: "malformed condition integer in a for block", body: `<for><cond><player level="oops"/></cond><add stat="pAtk" val="1"/></for>`},
		{name: "malformed condition integer in a func", body: `<for><add stat="pAtk" val="1"><player level="oops"/></add></for>`},
		{name: "unresolved table read as an empty integer", body: `<cond><player charges="#missing"/></cond>`},
		{name: "table reference where no table can be read", body: `<for><effect name="Buff" val="0"><cond><player level="#lvl"/></cond></effect></for>`},
		// attachEffect / attachFunc.
		{name: "malformed effect count", body: `<for><effect name="Buff" val="0" count="oops"/></for>`},
		{name: "malformed func value", body: `<for><add stat="pAtk" val="x"/></for>`},
		{name: "unknown effect name", body: `<for><effect name="Bogus" val="0"/></for>`},
		{name: "effect name of a class without an effect constructor", body: `<for><effect name="Template" val="0"/></for>`},
		{name: "fully-qualified effect name", body: `<for><effect name="net.sf.l2j.gameserver.skills.effects.EffectChanceSkillTrigger" val="0" triggeredId="1" chanceType="ON_HIT"/></for>`},
		{name: "nested effect", body: `<for><effect name="Buff" val="0"><effect name="Buff" val="0"/></effect></for>`},
		// makeSkills drops a level, then a template reads its position.
		{name: "level that does not build, with a for block", body: `<set name="mpConsume" val="x"/><for><add stat="pAtk" val="1"/></for>`},
		{name: "unknown skillType, with a cond", body: `<set name="skillType" val="BOGUS"/><cond><player level="1"/></cond>`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), abortFile(c.open, c.body))

			var buf bytes.Buffer
			table, err := LoadSkillDefinitions(dir, zerolog.New(&buf))
			if err != nil {
				t.Fatalf("LoadSkillDefinitions: %v", err)
			}
			if _, ok := table.Get(1, 1); !ok {
				t.Fatal("skill 1, before the malformed skill, not loaded")
			}
			for _, id := range []skill.ID{2, 3} {
				if _, ok := table.Get(id, 1); ok {
					t.Fatalf("skill %d loaded; the file stops at skill 2", id)
				}
			}
			if !strings.Contains(buf.String(), "fixture.xml") {
				t.Fatalf("log = %q, want it to name the file", buf.String())
			}
		})
	}
}
