package xml

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
)

func TestLoadSkillDefinitions(t *testing.T) {
	t.Parallel()
	dir := datapackPath(t, filepath.Join("data", "xml", "skills"))

	table, err := LoadSkillDefinitions(dir)
	if err != nil {
		t.Fatalf("LoadSkillDefinitions(%q) error: %v", dir, err)
	}

	// The full 34-file datapack loads 29742 distinct (id, level) skill
	// definitions with no dropped or duplicated entries.
	if got, want := table.Len(), 29742; got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}

	t.Run("drain absorb", func(t *testing.T) {
		// Life Drain absorbs 80% of the drain; Life Scavenge and Corpse Life
		// Drain absorb a flat per-level amount, which an enchant route
		// replaces; a plain damage skill absorbs nothing.
		for _, tc := range []struct {
			id    skill.ID
			level int
			part  float32
			abs   int
		}{
			{1090, 1, 0.8, 0},
			{1090, 6, 0.8, 0},
			{46, 1, 0, 105},
			{46, 15, 0, 243},
			{1151, 16, 0, 758},
			{1151, 101, 0, 682},
			{1343, 1, 0.5, 0},
			{1177, 1, 0, 0},
		} {
			d, ok := table.Get(tc.id, tc.level)
			if !ok || d.Extra().AbsorbPart != tc.part || d.Extra().AbsorbAbs != tc.abs {
				t.Fatalf("skill %d level %d absorb = (%v, %d) (loaded %v), want (%v, %d)", tc.id, tc.level, d.Extra().AbsorbPart, d.Extra().AbsorbAbs, ok, tc.part, tc.abs)
			}
		}
	})

	t.Run("servitor exp penalty", func(t *testing.T) {
		// Summon Kat the Cat sets expPenalty 0.3; Power Strike sets none.
		if d, ok := table.Get(1111, 1); !ok || d.Extra().ExpPenalty != float32(0.3) {
			t.Fatalf("skill 1111 level 1 ExpPenalty = %v (loaded %v), want 0.3", d.Extra().ExpPenalty, ok)
		}
		if d, ok := table.Get(3, 1); !ok || d.Extra().ExpPenalty != 0 {
			t.Fatalf("skill 3 level 1 ExpPenalty = %v (loaded %v), want 0", d.Extra().ExpPenalty, ok)
		}
	})

	t.Run("servitor lifetime and upkeep", func(t *testing.T) {
		// Summon Kat the Cat: a 20-minute lifetime losing 500 ms a second
		// idle and 1000 in combat, with crystal (D) upkeep from its level
		// tables (level 1: none; level 3: 1 at 4 steps; level 5: 1 at 14).
		for _, tc := range []struct {
			level, countOT, steps int
		}{{1, 0, 0}, {3, 1, 4}, {5, 1, 14}} {
			d, ok := table.Get(1111, tc.level)
			if !ok || d.Extra().SummonTotalLifeTime != 1200000 || d.Extra().SummonTimeLostIdle != 500 || d.Extra().SummonTimeLostActive != 1000 ||
				d.Extra().ItemConsumeIDOT != 1458 || d.Extra().ItemConsumeCountOT != tc.countOT || d.Extra().ItemConsumeSteps != tc.steps {
				t.Fatalf("skill 1111 level %d = total %d idle %d active %d upkeep %d x%d steps %d (loaded %v), want 1200000 500 1000 1458 x%d steps %d",
					tc.level, d.Extra().SummonTotalLifeTime, d.Extra().SummonTimeLostIdle, d.Extra().SummonTimeLostActive, d.Extra().ItemConsumeIDOT, d.Extra().ItemConsumeCountOT, d.Extra().ItemConsumeSteps, ok, tc.countOT, tc.steps)
			}
		}
		// Power Strike sets none of them.
		if d, ok := table.Get(3, 1); !ok || d.Extra().SummonTimeLostIdle != 0 || d.Extra().ItemConsumeIDOT != 0 || d.Extra().ItemConsumeSteps != 0 {
			t.Fatalf("skill 3 level 1 lifetime fields = idle %d upkeep %d steps %d (loaded %v), want zero", d.Extra().SummonTimeLostIdle, d.Extra().ItemConsumeIDOT, d.Extra().ItemConsumeSteps, ok)
		}
	})

	t.Run("regular level with table-substituted fields", func(t *testing.T) {
		d, ok := table.Get(3, 1)
		if !ok {
			t.Fatal("skill 3 level 1 not loaded")
		}
		if d.Name != "Power Strike" || d.MagicLevel != 3 || d.Power != 25.0 || d.MPConsume != 10 {
			t.Fatalf("skill 3 level 1 = %+v", d)
		}
		if d.Target != skill.TargetOne || d.SkillType != "PDAM" || d.Activation != skill.ActivationActive {
			t.Fatalf("skill 3 level 1 tags = target=%v skillType=%v activation=%v", d.Target, d.SkillType, d.Activation)
		}
		if d.CastRange != 40 || d.EffectRange != 400 || d.ReuseDelay != 13000 || d.HitTime != 1080 || d.CoolTime != 720 {
			t.Fatalf("skill 3 level 1 timing = %+v", d)
		}
		if !d.Overhit || !d.NextActionIsAttack || d.Extra().SoulShotBoost != 2.0 {
			t.Fatalf("skill 3 level 1 flags = %+v", d)
		}
		// PDAM defaults BaseCritRate to 0 and Offensive to true when the
		// level doesn't set either explicitly.
		if d.BaseCritRate != 0 || !d.Offensive {
			t.Fatalf("skill 3 level 1 defaults = baseCritRate=%d offensive=%v", d.BaseCritRate, d.Offensive)
		}

		last, ok := table.Get(3, 9)
		if !ok {
			t.Fatal("skill 3 level 9 not loaded")
		}
		if last.MagicLevel != 15 || last.Power != 70.0 || last.MPConsume != 19 {
			t.Fatalf("skill 3 level 9 = %+v", last)
		}
		if table.MaxLevel(3) != 9 {
			t.Fatalf("MaxLevel(3) = %d, want 9", table.MaxLevel(3))
		}
	})

	t.Run("enchant levels reuse the max regular level except for their own table row", func(t *testing.T) {
		regular37, ok := table.Get(1, 37)
		if !ok {
			t.Fatal("skill 1 level 37 not loaded")
		}
		if regular37.MagicLevel != 74 || regular37.Power != 2131.0 || regular37.MPConsume != 97 {
			t.Fatalf("skill 1 level 37 = %+v", regular37)
		}

		// Level 101 (first enchantLevels1 step): magicLvl and power come
		// from the enchant1-specific tables at their own row; mpConsume,
		// untouched by any <enchant1> tag, carries over from level 37.
		ench1, ok := table.Get(1, 101)
		if !ok {
			t.Fatal("skill 1 level 101 not loaded")
		}
		if ench1.MagicLevel != 76 || ench1.Power != 2151.0 || ench1.MPConsume != 97 {
			t.Fatalf("skill 1 level 101 = %+v", ench1)
		}

		// Level 141 (first enchantLevels2 step): mpConsume comes from the
		// enchant2-specific table at its own row; power, untouched by any
		// <enchant2> tag, carries over from level 37 rather than 101.
		ench2, ok := table.Get(1, 141)
		if !ok {
			t.Fatal("skill 1 level 141 not loaded")
		}
		if ench2.MagicLevel != 76 || ench2.Power != 2131.0 || ench2.MPConsume != 96 {
			t.Fatalf("skill 1 level 141 = %+v", ench2)
		}

		// MaxLevel ignores enchant levels (>= 99), reporting only the
		// highest regular level.
		if table.MaxLevel(1) != 37 {
			t.Fatalf("MaxLevel(1) = %d, want 37", table.MaxLevel(1))
		}
	})

	t.Run("magic skill with literal and initial-consume fields", func(t *testing.T) {
		d, ok := table.Get(2, 1)
		if !ok {
			t.Fatal("skill 2 level 1 not loaded")
		}
		if d.Name != "Confusion" || d.MagicLevel != 24 || d.Power != 80.0 {
			t.Fatalf("skill 2 level 1 = %+v", d)
		}
		if d.MPConsume != 9 || d.MPInitialConsume != 3 || !d.Magic {
			t.Fatalf("skill 2 level 1 consume/magic = %+v", d)
		}
		if d.CastRange != 600 || d.EffectRange != 1100 {
			t.Fatalf("skill 2 level 1 range = %+v", d)
		}
		// CONFUSION is a classified-offensive skill type even without an
		// explicit "offensive" attribute.
		if !d.Offensive {
			t.Fatal("skill 2 level 1 Offensive = false, want true")
		}
		// Not PDAM/BLOW, so BaseCritRate defaults to -1.
		if d.BaseCritRate != -1 {
			t.Fatalf("skill 2 level 1 BaseCritRate = %d, want -1", d.BaseCritRate)
		}
	})

	t.Run("self-target buff with defaulted range and table-driven aggro", func(t *testing.T) {
		d, ok := table.Get(4, 1)
		if !ok {
			t.Fatal("skill 4 level 1 not loaded")
		}
		if d.Name != "Dash" || d.Target != skill.TargetSelf || d.SkillType != "BUFF" {
			t.Fatalf("skill 4 level 1 = %+v", d)
		}
		// power has no <set> entry at all, so it keeps the zero default.
		if d.Power != 0 {
			t.Fatalf("skill 4 level 1 Power = %v, want 0", d.Power)
		}
		// castRange/effectRange are absent, so they keep their own defaults
		// (0 and -1) rather than each other's.
		if d.CastRange != 0 || d.EffectRange != -1 {
			t.Fatalf("skill 4 level 1 range = castRange=%d effectRange=%d", d.CastRange, d.EffectRange)
		}
		if d.AggroPoints != 204 {
			t.Fatalf("skill 4 level 1 AggroPoints = %d, want 204", d.AggroPoints)
		}
		// effectNpcId is absent, so it defaults to -1.
		if d.Extra().EffectNpcID != -1 {
			t.Fatalf("skill 4 level 1 EffectNpcID = %d, want -1", d.Extra().EffectNpcID)
		}
		// BUFF isn't a classified-offensive type, isn't a debuff, and
		// doesn't target CORPSE_MOB, so Offensive defaults to false.
		if d.Offensive {
			t.Fatal("skill 4 level 1 Offensive = true, want false")
		}
	})

	t.Run("effect skill delegation fields are loaded", func(t *testing.T) {
		d, ok := table.Get(454, 1)
		if !ok {
			t.Fatal("skill 454 level 1 not loaded")
		}
		if d.Extra().EffectID != 5123 || d.Extra().EffectLevel != 0 {
			t.Fatalf("skill 454 delegation fields = effectID %d effectLevel %d, want 5123/0", d.Extra().EffectID, d.Extra().EffectLevel)
		}
		if d.Extra().EffectNpcID != 13018 {
			t.Fatalf("skill 454 EffectNpcID = %d, want 13018", d.Extra().EffectNpcID)
		}
		referenced, ok := table.Get(5123, 1)
		if !ok {
			t.Fatal("referenced skill 5123 level 1 not loaded")
		}
		if len(referenced.Effects) == 0 {
			t.Fatal("referenced skill 5123 level 1 has no effect templates")
		}
	})

	t.Run("for block preserves effect templates and nested stat funcs", func(t *testing.T) {
		d, ok := table.Get(4, 1)
		if !ok {
			t.Fatal("skill 4 level 1 not loaded")
		}
		if len(d.Effects) != 1 {
			t.Fatalf("skill 4 level 1 Effects = %+v, want 1 entry", d.Effects)
		}
		e := d.Effects[0]
		if e.Name != "Buff" || e.Time != 15 || e.Count != 1 || e.Value != 0 || e.StackType != "speed_up_special" || e.StackOrder != 1 || !e.Icon {
			t.Fatalf("skill 4 level 1 effect = %+v", e)
		}
		if len(e.Funcs) != 1 {
			t.Fatalf("skill 4 level 1 effect funcs = %+v, want 1 entry", e.Funcs)
		}
		fn := e.Funcs[0]
		if fn.Op != skill.FuncAdd || fn.Stat != "runSpd" || fn.Value != 40 {
			t.Fatalf("skill 4 level 1 effect func = %+v", fn)
		}

		level2, ok := table.Get(4, 2)
		if !ok {
			t.Fatal("skill 4 level 2 not loaded")
		}
		if got := level2.Effects[0].StackOrder; got != 2 {
			t.Fatalf("skill 4 level 2 StackOrder = %v, want 2", got)
		}
		if got := level2.Effects[0].Funcs[0].Value; got != 66 {
			t.Fatalf("skill 4 level 2 runSpd func value = %v, want 66", got)
		}
	})

	t.Run("conditions preserve message attributes and resolved predicate tables", func(t *testing.T) {
		d, ok := table.Get(8, 7)
		if !ok {
			t.Fatal("skill 8 level 7 not loaded")
		}
		if len(d.Conditions) != 1 {
			t.Fatalf("skill 8 level 7 Conditions = %+v, want 1 entry", d.Conditions)
		}
		cond := d.Conditions[0]
		if cond.MessageID != 113 || !cond.AddName {
			t.Fatalf("skill 8 level 7 condition message = %+v", cond)
		}
		if cond.Root.Kind != "not" || len(cond.Root.Children) != 1 {
			t.Fatalf("skill 8 level 7 condition root = %+v", cond.Root)
		}
		player := cond.Root.Children[0]
		if player.Kind != "player" || player.Attrs["Charges"] != "7" {
			t.Fatalf("skill 8 level 7 nested player condition = %+v", player)
		}
	})

	t.Run("enchant for blocks override regular effects per enchant route", func(t *testing.T) {
		ench1, ok := table.Get(42, 101)
		if !ok {
			t.Fatal("skill 42 level 101 not loaded")
		}
		if len(ench1.Extra().SelfEffects) != 1 || len(ench1.Effects) != 0 {
			t.Fatalf("skill 42 level 101 effects = normal %+v self %+v", ench1.Effects, ench1.Extra().SelfEffects)
		}
		if e := ench1.Extra().SelfEffects[0]; e.Name != "Heal" || e.Value != 3 || e.Icon || e.Time != 1 || e.Count != 1 {
			t.Fatalf("skill 42 level 101 self effect = %+v", e)
		}

		ench2, ok := table.Get(42, 141)
		if !ok {
			t.Fatal("skill 42 level 141 not loaded")
		}
		if len(ench2.Extra().SelfEffects) != 1 {
			t.Fatalf("skill 42 level 141 SelfEffects = %+v, want 1 entry", ench2.Extra().SelfEffects)
		}
		if e := ench2.Extra().SelfEffects[0]; e.Name != "ManaHeal" || e.Value != 1 || e.Icon {
			t.Fatalf("skill 42 level 141 self effect = %+v", e)
		}
	})

	// The shipped data spells booleans both ways and relies on a present
	// "false" beating a true default, so a level's own boolean value has to
	// win over the loader's default in both directions and regardless of
	// case.
	t.Run("explicit booleans override their defaults in both directions", func(t *testing.T) {
		// canBeReflected/canBeDispeled are the two attributes that default
		// to true, so only a present "false" can distinguish a real read
		// from the default.
		d, ok := table.Get(1375, 1)
		if !ok {
			t.Fatal("skill 1375 level 1 not loaded")
		}
		if d.Name != "Heroic Grandeur" {
			t.Fatalf("skill 1375 level 1 Name = %q, want \"Heroic Grandeur\"", d.Name)
		}
		if d.CanBeReflected || d.CanBeDispelled {
			t.Fatalf("skill 1375 level 1 = canBeReflected=%v canBeDispeled=%v, want both false", d.CanBeReflected, d.CanBeDispelled)
		}

		// Skill 455 writes offensive="True" with a capital T, and SIGNET is
		// neither a classified-offensive type nor a debuff nor a CORPSE_MOB
		// target, so its Offensive would default to false: only a
		// case-insensitive read of the attribute makes it true.
		signet, ok := table.Get(455, 1)
		if !ok {
			t.Fatal("skill 455 level 1 not loaded")
		}
		if signet.SkillType != "SIGNET" || signet.Debuff || signet.Target == skill.TargetCorpseMob {
			t.Fatalf("skill 455 level 1 no longer defaults Offensive to false: %+v", signet)
		}
		if !signet.Offensive {
			t.Fatal("skill 455 level 1 Offensive = false, want true from offensive=\"True\"")
		}
	})

	// Every attribute name is a bare string key in the loader, so a mistyped
	// one is a silent default rather than an error. These are the optional
	// attributes whose absent value is distinguishable from any real one.
	t.Run("optional attributes decode to their own fields", func(t *testing.T) {
		cubic, ok := table.Get(10, 1)
		if !ok {
			t.Fatal("skill 10 level 1 not loaded")
		}
		if !cubic.IsCubic || cubic.Extra().NpcID != 1 {
			t.Fatalf("skill 10 level 1 = isCubic=%v npcId=%d, want true/1", cubic.IsCubic, cubic.Extra().NpcID)
		}

		negateStats, ok := table.Get(7003, 1)
		if !ok {
			t.Fatal("skill 7003 level 1 not loaded")
		}
		if got, want := negateStats.Extra().NegateTypes, []string{"BUFF", "DEBUFF"}; !slices.Equal(got, want) {
			t.Fatalf("skill 7003 level 1 NegateTypes = %v, want %v", got, want)
		}

		negateIDs, ok := table.Get(5102, 1)
		if !ok {
			t.Fatal("skill 5102 level 1 not loaded")
		}
		if got, want := negateIDs.Extra().NegateIDs, []int{5106, 5107, 5108, 5098}; !slices.Equal(got, want) {
			t.Fatalf("skill 5102 level 1 NegateIDs = %v, want %v", got, want)
		}

		// 2288 shares 2287's reuse group, so the parsed reference must be
		// the other skill's id rather than its own.
		shared, ok := table.Get(2288, 1)
		if !ok {
			t.Fatal("skill 2288 level 1 not loaded")
		}
		if shared.Extra().SharedReuse == nil || *shared.Extra().SharedReuse != (skill.Ref{ID: 2287, Level: 1}) {
			t.Fatalf("skill 2288 level 1 SharedReuse = %v, want {2287 1}", shared.Extra().SharedReuse)
		}

		// flyType/element are the two non-required enums, and flyRadius is
		// table-substituted alongside them.
		fly, ok := table.Get(5015, 1)
		if !ok {
			t.Fatal("skill 5015 level 1 not loaded")
		}
		if fly.Flight == nil || *fly.Flight != skill.FlightCharge {
			t.Fatalf("skill 5015 level 1 Flight = %v, want FlightCharge", fly.Flight)
		}
		if fly.Element != skill.ElementDark {
			t.Fatalf("skill 5015 level 1 Element = %v, want ElementDark", fly.Element)
		}
		if fly.Extra().FlyRadius != 400 {
			t.Fatalf("skill 5015 level 1 FlyRadius = %d, want 400", fly.Extra().FlyRadius)
		}
	})
}

// skillFixture wraps extra as the only non-required content of a one-level
// <skill> element that is otherwise valid, so an error case isolates the
// attribute or child under test.
func skillFixture(extra string) string {
	return `<list><skill id="1" name="x" levels="1"><set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/>` + extra + `</skill></list>`
}

func TestLoadSkillDefinitionsTrimsSetAttrs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), `<list><skill id="1" name="x" levels="1">
		<table name="#mp">12</table>
		<set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/>
		<set name=" mpConsume " val=" #mp "/>
	</skill></list>`)

	table, err := LoadSkillDefinitions(dir)
	if err != nil {
		t.Fatalf("LoadSkillDefinitions: %v", err)
	}
	d, ok := table.Get(1, 1)
	if !ok || d.MPConsume != 12 {
		t.Fatalf("skill 1 level 1 MPConsume = %v, want 12", d.MPConsume)
	}
}

// TestLoadSkillDefinitionsMalformedXMLFails checks that a file whose XML is
// not well-formed still aborts the whole load: only an individual <skill>
// element's data problem is tolerated (see
// TestLoadSkillDefinitionsSkipsMalformedSkills).
func TestLoadSkillDefinitionsMalformedXMLFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.xml")
	writeXMLFixture(t, path, `<list><skill id="1" name="x" levels="1" <set name="target" val="ONE"/></skill></list>`)
	if _, err := LoadSkillDefinitions(dir); err == nil {
		t.Fatal("expected an error for malformed xml, got nil")
	}
}

// TestConditionMessagePrecedence covers pr-reviews/478.md finding 1: a
// regular-level <cond> reads msg or msgId, never both
// (DocumentSkill.java:216-224), and an enchant-route cond reads only msg,
// ignoring msgId/addName entirely even when present
// (DocumentSkill.java:245-247, 289-291).
func TestConditionMessagePrecedence(t *testing.T) {
	t.Parallel()
	t.Run("regular cond: msg present wins over msgId", func(t *testing.T) {
		dir := t.TempDir()
		content := skillFixture(`<cond msg="both attrs present" msgId="113" addName="1"><player Charges="1"/></cond>`)
		writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), content)
		table, err := LoadSkillDefinitions(dir)
		if err != nil {
			t.Fatalf("LoadSkillDefinitions: %v", err)
		}
		def, ok := table.Get(1, 1)
		if !ok {
			t.Fatal("skill 1 level 1 not loaded")
		}
		if len(def.Conditions) != 1 {
			t.Fatalf("Conditions = %+v, want 1 entry", def.Conditions)
		}
		cond := def.Conditions[0]
		if cond.Message != "both attrs present" || cond.MessageID != 0 || cond.AddName {
			t.Fatalf("condition message = %+v, want only Message set", cond)
		}
	})

	t.Run("enchant1cond: msgId is never read, even when msg is absent and msgId is malformed", func(t *testing.T) {
		dir := t.TempDir()
		content := `<list><skill id="1" name="x" levels="1" enchantLevels1="1">` +
			`<set name="target" val="ONE"/><set name="skillType" val="PDAM"/><set name="operateType" val="ACTIVE"/>` +
			`<enchant1cond msgId="oops"><player Charges="1"/></enchant1cond>` +
			`</skill></list>`
		writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), content)
		table, err := LoadSkillDefinitions(dir)
		if err != nil {
			t.Fatalf("LoadSkillDefinitions: %v", err)
		}
		def, ok := table.Get(1, 101)
		if !ok {
			t.Fatal("skill 1 level 101 (enchant1) not loaded")
		}
		if len(def.Conditions) != 1 {
			t.Fatalf("Conditions = %+v, want 1 entry", def.Conditions)
		}
		cond := def.Conditions[0]
		if cond.Message != "" || cond.MessageID != 0 || cond.AddName {
			t.Fatalf("enchant1cond message = %+v, want zero value (msgId never consulted)", cond)
		}
	})
}

// TestSkillGrammarDegradesGracefully covers pr-reviews/478.md finding 2:
// an empty/predicate-less <cond/> and an unrecognized tag inside a <for>
// block tolerate the malformed content instead of failing the whole file,
// matching DocumentBase.java's parseCondition (returns null) and
// parseTemplate (no fall-through branch for an unknown tag). L2Skill.attach
// still adds the null condition, so the empty <cond/> stays as a clause
// that holds no condition (see condnull_test.go).
func TestSkillGrammarDegradesGracefully(t *testing.T) {
	t.Parallel()
	t.Run("empty cond is not a load failure", func(t *testing.T) {
		dir := t.TempDir()
		content := skillFixture(`<cond/>`)
		writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), content)
		table, err := LoadSkillDefinitions(dir)
		if err != nil {
			t.Fatalf("LoadSkillDefinitions: %v", err)
		}
		def, ok := table.Get(1, 1)
		if !ok {
			t.Fatal("skill 1 level 1 not loaded")
		}
		if len(def.Conditions) != 1 || !conditions.IsNull(def.Conditions[0].Root) {
			t.Fatalf("Conditions = %+v, want one clause that holds no condition", def.Conditions)
		}
	})

	t.Run("unrecognized tag inside a for block is skipped, not a load failure", func(t *testing.T) {
		dir := t.TempDir()
		content := skillFixture(`<for><bogusTag/><add stat="runSpd" val="5"/></for>`)
		writeXMLFixture(t, filepath.Join(dir, "fixture.xml"), content)
		table, err := LoadSkillDefinitions(dir)
		if err != nil {
			t.Fatalf("LoadSkillDefinitions: %v", err)
		}
		def, ok := table.Get(1, 1)
		if !ok {
			t.Fatal("skill 1 level 1 not loaded")
		}
		if len(def.Funcs) != 1 || def.Funcs[0].Stat != "runSpd" || def.Funcs[0].Value != 5 {
			t.Fatalf("Funcs = %+v, want the add op to survive the skipped tag", def.Funcs)
		}
	})
}
