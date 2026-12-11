package xml

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	gameskill "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
	"github.com/rs/zerolog"
)

// fakeWearingActor is a minimal stat.Actor+conditions.Actor/PlayerActor
// double: only IsWearingType reports anything meaningful, which is all
// TestConditionalStatFuncsBuildForEveryShippedSkill's using-kind assertion
// needs.
type fakeWearingActor struct{ mask int }

func (fakeWearingActor) STR() int                          { return 0 }
func (fakeWearingActor) CON() int                          { return 0 }
func (fakeWearingActor) DEX() int                          { return 0 }
func (fakeWearingActor) INT() int                          { return 0 }
func (fakeWearingActor) WIT() int                          { return 0 }
func (fakeWearingActor) MEN() int                          { return 0 }
func (fakeWearingActor) LevelMod() float64                 { return 1 }
func (fakeWearingActor) IsSummon() bool                    { return false }
func (fakeWearingActor) Level() int                        { return 1 }
func (fakeWearingActor) HPRatio() float64                  { return 1 }
func (fakeWearingActor) MPRatio() float64                  { return 1 }
func (fakeWearingActor) X() int                            { return 0 }
func (fakeWearingActor) Y() int                            { return 0 }
func (fakeWearingActor) Z() int                            { return 0 }
func (fakeWearingActor) IsMoving() bool                    { return false }
func (fakeWearingActor) IsRunning() bool                   { return false }
func (fakeWearingActor) IsRiding() bool                    { return false }
func (fakeWearingActor) IsFlying() bool                    { return false }
func (fakeWearingActor) IsBehind(conditions.Actor) bool    { return false }
func (fakeWearingActor) IsInFrontOf(conditions.Actor) bool { return false }
func (fakeWearingActor) ActiveSkillLevel(int) (int, bool)  { return 0, false }
func (fakeWearingActor) ActiveEffectLevel(int) (int, bool) { return 0, false }
func (fakeWearingActor) IsNight() bool                     { return false }
func (fakeWearingActor) IsSitting() bool                   { return false }
func (fakeWearingActor) IsInOlympiadMode() bool            { return false }
func (fakeWearingActor) IsHero() bool                      { return false }
func (fakeWearingActor) PkKills() int                      { return 0 }
func (fakeWearingActor) PledgeClass() int                  { return 0 }
func (fakeWearingActor) IsClanLeader() bool                { return false }
func (fakeWearingActor) HasClan() bool                     { return false }
func (fakeWearingActor) ClanCastleID() int                 { return 0 }
func (fakeWearingActor) ClanHasAnyCastle() bool            { return false }
func (fakeWearingActor) ClanHallID() int                   { return 0 }
func (fakeWearingActor) ClanHasAnyClanHall() bool          { return false }
func (fakeWearingActor) Race() int                         { return 0 }
func (fakeWearingActor) Sex() int                          { return 0 }
func (fakeWearingActor) WeightPenalty() int                { return 0 }
func (fakeWearingActor) InventorySize() int                { return 0 }
func (fakeWearingActor) InventoryLimit() int               { return 0 }
func (fakeWearingActor) Charges() int                      { return 0 }
func (a fakeWearingActor) IsWearingType(mask int) bool     { return a.mask&mask != 0 }
func (fakeWearingActor) TargetID() (int, bool)             { return 0, false }
func (fakeWearingActor) RaceOrdinal() (int, bool)          { return 0, false }

var (
	_ stat.Actor       = fakeWearingActor{}
	_ conditions.Actor = fakeWearingActor{}
)

// TestConditionalStatFuncsBuildForEveryShippedSkill covers issue #1499's
// acceptance criteria directly against the real datapack: every shipped
// skill's conditional stat funcs (statFuncs' <using>/<player>/<and>/<not>/
// <game> predicates) build without the former "not wired yet" refusal, and
// a character holding one of the affected core masteries enters the world
// (ApplyTransientPassiveSkill succeeds) with the bonus gated correctly by
// its equipped item type.
//
// effect.New also validates that the effect template's own name resolves to
// a known core effect kind — a broader claim than #1499 makes. The only
// shipped names that legitimately fail this are the unresolved "#table"
// reference names (e.g. "#effectname1") tracked by #1516 — a loader defect,
// not a missing effect kind — so this loop only tolerates
// effect.ErrUnsupportedCoreEffect for a name starting with "#". Any other
// unsupported-core-effect name, or any other error (including one from
// statFuncs), still fails the test: #1517 closed the last real coreKinds
// gap (the Signet family and ClanGate), so a new one here means a shipped
// template has genuinely gone unhandled again.
func TestConditionalStatFuncsBuildForEveryShippedSkill(t *testing.T) {
	t.Parallel()
	dir := datapackPath(t, filepath.Join("data", "xml", "skills"))
	table, err := LoadSkillDefinitions(dir, zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadSkillDefinitions(%q) error: %v", dir, err)
	}

	built := 0
	for _, def := range table.All() {
		switch def.Activation {
		case skill.ActivationPassive:
			if _, err := effect.PassiveFuncs(def); err != nil {
				t.Fatalf("PassiveFuncs(skill %d level %d %q): %v", def.ID, def.Level, def.Name, err)
			}
			built++
		default:
			for _, eff := range def.Effects {
				if _, err := effect.New(effect.SkillFromDefinition(def), eff); err != nil {
					if errors.Is(err, effect.ErrUnsupportedCoreEffect) && strings.HasPrefix(eff.Name, "#") {
						continue
					}
					t.Fatalf("effect.New(skill %d level %d %q, effect %q): %v", def.ID, def.Level, def.Name, eff.Name, err)
				}
				built++
			}
			for _, eff := range def.Extra().SelfEffects {
				if _, err := effect.New(effect.SkillFromDefinition(def), eff); err != nil {
					if errors.Is(err, effect.ErrUnsupportedCoreEffect) && strings.HasPrefix(eff.Name, "#") {
						continue
					}
					t.Fatalf("effect.New(skill %d level %d %q, self-effect %q): %v", def.ID, def.Level, def.Name, eff.Name, err)
				}
				built++
			}
		}
	}
	if built == 0 {
		t.Fatal("expected at least one built skill/effect, got 0 — datapack may not have loaded")
	}

	t.Run("Armor Mastery rEvas applies only while wearing light armor", func(t *testing.T) {
		def, ok := table.Get(142, 5)
		if !ok {
			t.Fatal("skill 142 level 5 not loaded")
		}
		funcs, err := effect.PassiveFuncs(*def)
		if err != nil {
			t.Fatalf("PassiveFuncs(skill 142 level 5): %v", err)
		}
		var rEvasFunc, pDefFunc bool
		for _, fn := range funcs {
			if fn.Cond == nil {
				pDefFunc = true
				continue
			}
			rEvasFunc = true
			const lightMask = 1 << 15 // item.ArmorLight.Mask()
			if !fn.Cond.Test(fakeWearingActor{mask: lightMask}, nil, nil) {
				t.Error("rEvas bonus should apply while wearing light armor")
			}
			if fn.Cond.Test(fakeWearingActor{mask: 0}, nil, nil) {
				t.Error("rEvas bonus should not apply while not wearing light armor")
			}
		}
		if !rEvasFunc || !pDefFunc {
			t.Fatalf("expected both an unconditional pDef func and a conditional rEvas func, got funcs=%+v", funcs)
		}

		if err := gameskill.NewPersistence(nil, table).ApplyTransientPassiveSkill(&player.Character{}, 142, 0, 5); err != nil {
			t.Fatalf("ApplyTransientPassiveSkill(skill 142 level 5) error: %v", err)
		}
	})
}

// TestEveryShippedSkillConditionCompiles loads every shipped skill and
// compiles each skill-level <cond> clause into its runnable condition: the
// cast path evaluates these, and a clause that cannot compile would refuse
// its skill outright. The shipped set covers player (Charges, level, hp, mp,
// flying, riding, olympiad, weight, invSize, castle, clanHall, insidePoly,
// active_skill_id_lvl, battle_force, spell_force, seed_*), target
// (active_skill_id, hp_min_max, npcId, race_id) and using kind.
func TestEveryShippedSkillConditionCompiles(t *testing.T) {
	t.Parallel()
	dir := datapackPath(t, filepath.Join("data", "xml", "skills"))
	table, err := LoadSkillDefinitions(dir, zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadSkillDefinitions(%q) error: %v", dir, err)
	}
	skills := map[skill.ID]bool{}
	for _, def := range table.All() {
		for _, clause := range def.Conditions {
			if _, err := conditions.Compile(clause.Root); err != nil {
				t.Errorf("skill %d level %d %q: %v", def.ID, def.Level, def.Name, err)
			}
			skills[def.ID] = true
		}
	}
	// 262 shipped <skill> elements carry a skill-level <cond>.
	if len(skills) != 262 {
		t.Fatalf("skills with a compiled <cond> = %d, want 262", len(skills))
	}
}

// TestSkillStackTypeComesFromFirstShippedTemplate pins, against the shipped
// XML, the stack type the buff-cap guard reads for skills whose effect
// templates carry different stack types: it is the first template's, in
// document order, for every effect the skill applies.
func TestSkillStackTypeComesFromFirstShippedTemplate(t *testing.T) {
	t.Parallel()
	dir := datapackPath(t, filepath.Join("data", "xml", "skills"))
	table, err := LoadSkillDefinitions(dir, zerolog.Nop())
	if err != nil {
		t.Fatalf("LoadSkillDefinitions(%q) error: %v", dir, err)
	}
	for _, tc := range []struct {
		id     skill.ID
		first  string
		second string
	}{
		{396, "hero_buff", "abnormal_debuff_invincibility"},
		{1411, "abnormal_buff_invincibility", "abnormal_debuff_invincibility"},
		{4471, "pa_up", "pd_up"},
		{5145, "multi_debuff", "abnormal_buff_invincibility"},
	} {
		def, ok := table.Get(tc.id, 1)
		if !ok {
			t.Fatalf("skill %d level 1 missing", tc.id)
		}
		if len(def.Effects) != 2 || def.Effects[1].StackType != tc.second {
			t.Fatalf("skill %d effects = %+v, want two templates, second %q", tc.id, def.Effects, tc.second)
		}
		if got := effect.SkillFromDefinition(*def).StackType; got != tc.first {
			t.Fatalf("SkillFromDefinition(skill %d).StackType = %q, want first template's %q", tc.id, got, tc.first)
		}
	}
}

// TestLoadSkillDefinitionsSkipsMalformedSkills checks that a single <skill>
// element with a data problem is logged and not loaded rather than aborting
// the whole load: a level's own values fail in DocumentSkill.makeSkills'
// per-level try/catch ("Failed parsing skill."), anything else stops the
// file in DocumentBase.parse (see skill_file_abort_test.go).
func TestLoadSkillDefinitionsSkipsMalformedSkills(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	cases := []struct {
		name    string
		content string
	}{
		{
			name:    "missing required skillType attribute",
			content: `<list><skill id="1" name="x" levels="1"><set name="target" val="ONE"/><set name="operateType" val="ACTIVE"/></skill></list>`,
		},
		{
			name:    "missing required target attribute",
			content: `<list><skill id="1" name="x" levels="1"><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/></skill></list>`,
		},
		{
			name:    "unknown target tag",
			content: `<list><skill id="1" name="x" levels="1"><set name="target" val="NOT_A_TARGET"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/></skill></list>`,
		},
		{
			// power's undefined-table substitution reads as "" (an
			// unresolved reference does not itself fail the level), and ""
			// then fails power's own float64 parse — the level is skipped
			// for that reason.
			name:    "value references an undefined table, and the resulting empty value fails to parse",
			content: `<list><skill id="1" name="x" levels="1"><set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/><set name="power" val="#missing"/></skill></list>`,
		},
		{
			name:    "table name missing the '#' prefix",
			content: `<list><skill id="1" name="x" levels="1"><table name="power"> 1 </table><set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/></skill></list>`,
		},
		{
			name:    "non-numeric level count",
			content: `<list><skill id="1" name="x" levels="oops"><set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/></skill></list>`,
		},
		{
			name:    "unknown operateType tag",
			content: skillFixture(`<set name="operateType" val="NOT_AN_OPERATE_TYPE"/>`),
		},
		{
			name:    "malformed integer attribute",
			content: skillFixture(`<set name="mpConsume" val="oops"/>`),
		},
		{
			name:    "malformed float attribute",
			content: skillFixture(`<set name="power" val="oops"/>`),
		},
		{
			name:    "unknown element tag",
			content: skillFixture(`<set name="element" val="NOT_AN_ELEMENT"/>`),
		},
		{
			name:    "unknown flyType tag",
			content: skillFixture(`<set name="flyType" val="NOT_A_FLY_TYPE"/>`),
		},
		{
			name:    "malformed sharedReuse pair",
			content: skillFixture(`<set name="sharedReuse" val="not-a-pair-of-ints"/>`),
		},
		{
			name:    "malformed negateId list",
			content: skillFixture(`<set name="negateId" val="1,oops"/>`),
		},
		{
			name:    "effect without a name",
			content: skillFixture(`<for><effect count="1" time="1" val="0"/></for>`),
		},
		{
			name:    "effect without a value",
			content: skillFixture(`<for><effect name="Buff" count="1" time="1"/></for>`),
		},
		{
			name:    "malformed effect count literal",
			content: skillFixture(`<for><effect name="Buff" val="0" count="oops"/></for>`),
		},
		{
			name:    "unknown effect abnormal visual",
			content: skillFixture(`<for><effect name="Buff" val="0" abnormal="NULL"/></for>`),
		},
		{
			name:    "stat func without a value",
			content: skillFixture(`<for><add stat="runSpd"/></for>`),
		},
		{
			name:    "malformed condition msgId literal",
			content: skillFixture(`<cond msgId="oops"><player Charges="1"/></cond>`),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(dir, "fixture.xml")
			writeXMLFixture(t, path, c.content)

			var buf bytes.Buffer
			table, err := LoadSkillDefinitions(dir, zerolog.New(&buf))
			if err != nil {
				t.Fatalf("LoadSkillDefinitions: unexpected error for %s: %v", c.name, err)
			}
			if _, ok := table.Get(1, 1); ok {
				t.Fatalf("%s: malformed skill 1 should have been skipped", c.name)
			}
			got := buf.String()
			if !strings.Contains(got, "fixture.xml") {
				t.Fatalf("%s: log output = %q, want it to name the file", c.name, got)
			}
		})
	}

	t.Run("empty directory", func(t *testing.T) {
		empty := t.TempDir()
		if _, err := LoadSkillDefinitions(empty, zerolog.Nop()); err == nil {
			t.Fatal("expected an error for an empty directory, got nil")
		}
	})

	t.Run("missing directory", func(t *testing.T) {
		if _, err := LoadSkillDefinitions(filepath.Join(dir, "does-not-exist"), zerolog.Nop()); err == nil {
			t.Fatal("expected an error for a missing directory, got nil")
		}
	})
}

// TestLoadSkillDefinitionsUndefinedTableRefInCondition checks that an
// unresolved "#name" table reference is itself logged and read as "", as
// DocumentSkill.getTableValue (DocumentSkill.java:55-81) catches the lookup
// failure and returns "". A condition decodes that value while it loads
// (DocumentBase.parsePlayerCondition: Integer.decode("") throws), so the
// skill is not loaded.
func TestLoadSkillDefinitionsUndefinedTableRefInCondition(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.xml")
	writeXMLFixture(t, path, `<list><skill id="1" name="x" levels="1"><set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/><cond><player Charges="#missing"/></cond></skill></list>`)

	var buf bytes.Buffer
	table, err := LoadSkillDefinitions(dir, zerolog.New(&buf))
	if err != nil {
		t.Fatalf("LoadSkillDefinitions: unexpected error: %v", err)
	}
	if _, ok := table.Get(1, 1); ok {
		t.Fatal("skill 1 level 1 loaded; its Charges condition reads \"\", which does not decode")
	}

	got := buf.String()
	if !strings.Contains(got, "fixture.xml") || !strings.Contains(got, "\"skill\":1") || !strings.Contains(got, "unresolved") {
		t.Fatalf("log output = %q, want it to name the file, skill id and the unresolved table value", got)
	}
}

// TestLoadSkillDefinitionsDropsTheMalformedLevelAndItsLaterLevels checks
// that a level whose values do not build drops itself and every later level
// of its route, keeping the earlier ones. DocumentSkill.makeSkills
// (DocumentSkill.java:324-367) catches each level's failure, but inserts
// each level at its route position (ArrayList.add(index, ...)); once one is
// missing, every later insert is past the end of the list and throws too.
func TestLoadSkillDefinitionsDropsTheMalformedLevelAndItsLaterLevels(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.xml")
	writeXMLFixture(t, path, `<list><skill id="5" name="x" levels="3">
		<table name="#mp"> 10 oops 30 </table>
		<set name="target" val="ONE"/>
		<set name="skillType" val="PDAM"/>
		<set name="operateType" val="ACTIVE"/>
		<set name="mpConsume" val="#mp"/>
	</skill></list>`)

	var buf bytes.Buffer
	table, err := LoadSkillDefinitions(dir, zerolog.New(&buf))
	if err != nil {
		t.Fatalf("LoadSkillDefinitions: unexpected error: %v", err)
	}

	if def, ok := table.Get(5, 1); !ok || def.MPConsume != 10 {
		t.Fatalf("skill 5 level 1 = %+v, %v, want MPConsume 10", def, ok)
	}
	if _, ok := table.Get(5, 2); ok {
		t.Fatal("skill 5 level 2 should have been dropped (mpConsume = \"oops\")")
	}
	if _, ok := table.Get(5, 3); ok {
		t.Fatal("skill 5 level 3 should have been dropped after level 2")
	}

	got := buf.String()
	if !strings.Contains(got, "fixture.xml") || !strings.Contains(got, "\"skill\":5") || !strings.Contains(got, "\"level\":2") {
		t.Fatalf("log output = %q, want it to name the file, skill id, and level 2", got)
	}
}

func (fakeWearingActor) CurrentHeading() int { return 0 }
