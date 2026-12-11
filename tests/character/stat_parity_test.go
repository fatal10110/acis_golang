package character

import (
	"context"
	"slices"
	"testing"

	gamesql "github.com/fatal10110/acis_golang/internal/gameserver/data/sql"
	"github.com/fatal10110/acis_golang/internal/gameserver/data/sql/sqltest"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/network"
	skillstate "github.com/fatal10110/acis_golang/internal/gameserver/skill"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/item"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/modbuild"
	"github.com/fatal10110/acis_golang/shared/skill/modifier"
)

// The stat parity scenarios build a creature twice, once in the server and
// once through the plain constructor from the same templates, skills and gear,
// and require every stat of the two to be equal.

const (
	parityLevel = 40

	paritySwordID int32 = 65101
	parityChestID int32 = 65102
	parityLegsID  int32 = 65103
	parityRingID  int32 = 65104

	parityMasterySkill = 9101 // gated by the weapon and armor worn
	parityBodySkill    = 9102 // attributes, vitals, a low-HP bonus
	parityMoveSkill    = 9103 // speeds and rates, a bonus while riding
	parityBuffSkill    = 9104

	parityStriderNPC = 12526
	parityWyvernNPC  = 12621
	parityMountLevel = 55
)

// plainSheet is every player stat the two sides are compared on.
type plainSheet struct {
	STR, CON, DEX, INT, WIT, MEN             int
	PAtk, PDef, MAtk, MDef                   float64
	CritRate, MCritRate, RunSpeed, WalkSpeed float64
	SwimSpeed, MaxHP, MaxMP, MaxCP           float64
	Accuracy, Evasion, AtkSpd, CastSpd       int
	WeightLimit                              int
}

func parityClass() *player.Template {
	t := gameservertest.ClassTemplate()
	t.STR, t.CON, t.DEX, t.INT, t.WIT, t.MEN = 40, 43, 30, 21, 11, 25
	t.PAtk, t.PDef, t.MAtk, t.MDef = 4, 80, 6, 41
	for level := 2; level <= parityLevel; level++ {
		t.HPTable = append(t.HPTable, 80+11.83*float64(level))
		t.MPTable = append(t.MPTable, 30+5.46*float64(level))
		t.CPTable = append(t.CPTable, 32+4.73*float64(level))
	}
	return t
}

func parityGear() []*item.Template {
	enchant := func(stat string) item.StatModifier {
		return item.StatModifier{Op: item.FuncEnchant, Stat: stat}
	}
	add := func(stat string, v float64) item.StatModifier {
		return item.StatModifier{Op: item.FuncAdd, Stat: stat, Value: v}
	}
	set := func(stat string, v float64) item.StatModifier {
		return item.StatModifier{Op: item.FuncSet, Stat: stat, Value: v}
	}
	armor := func(id int32, slot item.Slot, mods ...item.StatModifier) *item.Template {
		return &item.Template{
			ID: id, Name: "Parity armor", Kind: item.KindArmor, Slot: slot, Crystal: item.CrystalD, Duration: -1,
			Armor: &item.ArmorDetail{Type: item.ArmorHeavy}, Modifiers: mods,
		}
	}
	return []*item.Template{
		{
			ID: paritySwordID, Name: "Parity sword", Kind: item.KindWeapon, Slot: item.SlotRHand, Crystal: item.CrystalD,
			Duration: -1, Weapon: &item.WeaponDetail{Type: item.WeaponSword},
			Modifiers: []item.StatModifier{
				set("pAtk", 79), set("mAtk", 54), set("pAtkSpd", 379), set("rCrit", 8),
				enchant("pAtk"), enchant("mAtk"), add("accCombat", -3.75),
			},
		},
		armor(parityChestID, item.SlotChest, add("pDef", 91), enchant("pDef"), add("rEvas", -2)),
		armor(parityLegsID, item.SlotLegs, add("pDef", 57), enchant("pDef")),
		{
			ID: parityRingID, Name: "Parity ring", Kind: item.KindArmor, Slot: item.SlotLRFinger, Duration: -1,
			Armor: &item.ArmorDetail{Type: item.ArmorNone}, Modifiers: []item.StatModifier{add("mDef", 9), enchant("mDef")},
		},
	}
}

// paritySkills are the skills of the scenarios. No stat takes two functions of
// one calculation phase from two skills, so the order the server happens to
// restore them in cannot show.
func paritySkills() []modelskill.Definition {
	when := func(kind, key, value string) *modelskill.Condition {
		return &modelskill.Condition{Kind: kind, Attrs: map[string]string{key: value}}
	}
	fn := func(op modelskill.FuncOp, stat string, v float64, cond *modelskill.Condition) modelskill.FuncTemplate {
		return modelskill.FuncTemplate{Op: op, Stat: stat, Value: v, Condition: cond}
	}
	passive := func(id modelskill.ID, funcs ...modelskill.FuncTemplate) modelskill.Definition {
		return modelskill.Definition{ID: id, Level: 1, Activation: modelskill.ActivationPassive, Funcs: funcs}
	}
	heavy, sword := when("using", "kind", "HEAVY"), when("using", "kind", "SWORD")
	return []modelskill.Definition{
		passive(creaturestat.PlayerExpertiseSkillID),
		passive(parityMasterySkill,
			fn(modelskill.FuncMul, "pDef", 1.13, heavy),
			fn(modelskill.FuncAdd, "accCombat", 6, sword),
			fn(modelskill.FuncMul, "pAtk", 1.085, sword),
		),
		passive(parityBodySkill,
			fn(modelskill.FuncAdd, "STR", 2, nil),
			fn(modelskill.FuncAdd, "CON", 1, nil),
			fn(modelskill.FuncAdd, "DEX", 3, nil),
			fn(modelskill.FuncMul, "maxHp", 1.1, nil),
			fn(modelskill.FuncAdd, "maxHp", 60, nil),
			fn(modelskill.FuncMul, "maxMp", 1.2, nil),
			fn(modelskill.FuncAdd, "maxCp", 40, nil),
			fn(modelskill.FuncAdd, "pAtk", 120, when("player", "hp", "50")),
		),
		passive(parityMoveSkill,
			fn(modelskill.FuncAdd, "runSpd", 7, nil),
			fn(modelskill.FuncAdd, "runSpd", 20, when("player", "riding", "true")),
			fn(modelskill.FuncMul, "pAtkSpd", 1.08, nil),
			fn(modelskill.FuncMul, "mAtkSpd", 1.15, nil),
			fn(modelskill.FuncMul, "rCrit", 1.2, nil),
			fn(modelskill.FuncAdd, "rEvas", 4, nil),
			fn(modelskill.FuncMul, "weightLimit", 1.3, nil),
		),
	}
}

func parityBuffFuncs() []modelskill.FuncTemplate {
	return []modelskill.FuncTemplate{
		{Op: modelskill.FuncMul, Stat: "mAtk", Value: 1.55},
		{Op: modelskill.FuncAdd, Stat: "runSpd", Value: 33},
		{Op: modelskill.FuncMul, Stat: "mDef", Value: 1.23},
	}
}

// parityMount is the pet data of a mount at the level it is ridden at, as the
// server's template and as the plain input's numbers.
func parityMount(npcID int, kind creaturestat.PlayerMountKind) (*npc.Template, *creaturestat.PlayerMount) {
	row := npc.PetLevelStats{
		MaxMeal: 100, MountMealInNormal: 1, MealInBattle: 1,
		MountBaseSpeed: 187, MountWaterSpeed: 91, MountFlySpeed: 251,
		MountAtkSpd: 278, MountPAtk: 613, MountMAtk: 427,
	}
	tmpl := &npc.Template{ID: npcID, Pet: &npc.PetData{Levels: map[int]npc.PetLevelStats{parityMountLevel: row}}}
	return tmpl, &creaturestat.PlayerMount{
		Kind: kind, Level: parityMountLevel,
		RunSpeed: row.MountBaseSpeed, SwimSpeed: row.MountWaterSpeed, FlySpeed: row.MountFlySpeed,
		AtkSpd: row.MountAtkSpd, PAtk: row.MountPAtk, MAtk: row.MountMAtk,
	}
}

func TestPlainPlayerStatsMatchServer(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		expertise bool
	}{
		{"gear within grade", true},
		{"gear over grade", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			testPlainPlayerStats(t, tc.expertise)
		})
	}
}

func testPlainPlayerStats(t *testing.T, expertise bool) {
	class := parityClass()
	gear := item.NewTable(append(gameservertest.ItemTemplates().All(), parityGear()...))
	defs := paritySkills()
	db := sqltest.SharedDB(t)
	skills := skillstate.NewPersistence(gamesql.NewSkillSaveStore(db), modelskill.NewTable(defs), gamesql.NewCharacterSkillStore(db))
	striderTmpl, strider := parityMount(parityStriderNPC, creaturestat.PlayerMountStrider)
	wyvernTmpl, wyvern := parityMount(parityWyvernNPC, creaturestat.PlayerMountWyvern)

	srv := gameservertest.Boot(t,
		gameservertest.WithClassTemplate(class),
		gameservertest.WithItemTemplates(gear),
		gameservertest.WithSkills(skills),
		gameservertest.WithNPCs(npc.NewTable([]*npc.Template{striderTmpl, wyvernTmpl})),
		gameservertest.WithCharacter("Parity", parityLevel, 0),
		gameservertest.WithWantChars(1),
	)
	objID := srv.SoleObjectID(t)

	var known []*modelskill.Definition
	for i := range defs {
		if defs[i].ID == creaturestat.PlayerExpertiseSkillID && !expertise {
			continue
		}
		known = append(known, &defs[i])
		if err := srv.KnownSkills.SetKnownSkill(context.Background(), objID, 0, int(defs[i].ID), 1); err != nil {
			t.Fatalf("grant skill %d: %v", defs[i].ID, err)
		}
	}

	var worn []creaturestat.PlayerWornItem
	for _, w := range []struct {
		template      int32
		slot, enchant int
	}{
		{paritySwordID, itemcontainer.RHand, 7},
		{parityChestID, itemcontainer.Chest, 5},
		{parityLegsID, itemcontainer.Legs, 3},
		{parityRingID, itemcontainer.LFinger, 4},
		{parityRingID, itemcontainer.RFinger, 0},
	} {
		inst := &item.Instance{
			ObjectID: srv.NewObjectID(), TemplateID: w.template, OwnerID: objID, Count: 1,
			EnchantLevel: w.enchant, Location: item.LocationPaperdoll, LocationData: w.slot,
		}
		if err := srv.Items.Create(context.Background(), objID, *inst); err != nil {
			t.Fatalf("seed worn item %d: %v", w.template, err)
		}
		tmpl, _ := gear.Get(w.template)
		worn = append(worn, creaturestat.PlayerWornItem{Item: modbuild.ItemOwner{Inst: inst, Tmpl: tmpl}})
	}

	enterWorldQuiet(t, srv.Client)
	obj, ok := srv.State.Player(objID)
	if !ok {
		t.Fatalf("player %d not in the world", objID)
	}
	live, ok := network.OnlineCharacter(obj)
	if !ok {
		t.Fatalf("player %d has no character", objID)
	}

	input := creaturestat.PlayerInput{
		Template: creaturestat.PlayerTemplate{
			STR: class.STR, CON: class.CON, DEX: class.DEX, INT: class.INT, WIT: class.WIT, MEN: class.MEN,
			PAtk: class.PAtk, PDef: class.PDef, MAtk: class.MAtk, MDef: class.MDef,
			RunSpeed: int(class.RunSpeed), WalkSpeed: int(class.WalkSpeed), SwimSpeed: class.SwimSpeed,
		},
		Level:  parityLevel,
		Worn:   worn,
		Skills: known,
	}

	// compare reads the server's stats on the player's queue, builds the plain
	// player for the same moment and requires the two to agree.
	compare := func(step string) plainSheet {
		t.Helper()
		var server plainSheet
		var situation creaturestat.PlayerSituation
		onPlayerRead(t, srv, objID, func() {
			res := live.ResourceValues()
			server = plainSheet{
				STR: live.STR(), CON: live.CON(), DEX: live.DEX(), INT: live.INT(), WIT: live.WIT(), MEN: live.MEN(),
				PAtk: live.PAtk(), PDef: live.PDef(), MAtk: live.MAtk(), MDef: live.MDef(),
				CritRate: live.CriticalRate(), MCritRate: live.MagicCriticalRate(),
				RunSpeed: live.RunSpeed(), WalkSpeed: live.WalkSpeed(), SwimSpeed: live.SwimSpeed(),
				MaxHP: res.MaxHP, MaxMP: res.MaxMP, MaxCP: res.MaxCP,
				Accuracy: live.Accuracy(), Evasion: live.Evasion(),
				AtkSpd: live.AttackSpeed(), CastSpd: live.MagicAttackSpeed(),
				WeightLimit: live.WeightLimit(),
			}
			situation.HPRatio = live.HP() / res.MaxHP
			situation.MPRatio = live.MPValue() / res.MaxMP
			situation.Running = live.Running()
		})

		in := input
		in.Situation = &situation
		p, unevaluated, err := creaturestat.NewPlainPlayer(in)
		if err != nil {
			t.Fatalf("%s: NewPlainPlayer: %v", step, err)
		}
		if len(unevaluated) != 0 {
			t.Fatalf("%s: %d modifiers unevaluated with a situation", step, len(unevaluated))
		}
		r, f := p.Chain, p.Facts
		plain := plainSheet{
			STR: f.STR(), CON: f.CON(), DEX: f.DEX(), INT: f.INT(), WIT: f.WIT(), MEN: f.MEN(),
			PAtk: creaturestat.PlayerPAtk(r, f, nil), PDef: creaturestat.PlayerPDef(r, f, nil),
			MAtk: creaturestat.PlayerMAtk(r, f, nil, nil), MDef: creaturestat.PlayerMDef(r, f, nil, nil),
			CritRate:  creaturestat.PlayerCriticalRate(r, f, nil),
			MCritRate: creaturestat.PlayerMagicCriticalRate(r, f, nil, nil),
			RunSpeed:  creaturestat.PlayerRunSpeed(r, f), WalkSpeed: creaturestat.PlayerWalkSpeed(r, f),
			SwimSpeed: creaturestat.PlayerSwimSpeed(r, f),
			MaxHP:     creaturestat.PlayerMaxHP(r, f, class.HPTable[parityLevel-1]),
			MaxMP:     creaturestat.PlayerMaxMP(r, f, class.MPTable[parityLevel-1]),
			MaxCP:     creaturestat.PlayerMaxCP(r, f, class.CPTable[parityLevel-1]),
			Accuracy:  creaturestat.PlayerAccuracy(r, f), Evasion: creaturestat.PlayerEvasion(r, f, nil),
			AtkSpd: creaturestat.PlayerAttackSpeed(r, f), CastSpd: creaturestat.PlayerCastSpeed(r, f),
			WeightLimit: creaturestat.PlayerWeightLimit(r, f, 1, p.Self),
		}
		if plain != server {
			t.Fatalf("%s: plain stats differ from the server's\nplain  %+v\nserver %+v", step, plain, server)
		}
		return server
	}

	onPlayerRead(t, srv, objID, func() { live.SetHP(live.ResourceValues().MaxHP) })
	standing := compare("on foot")
	unskilled := input
	unskilled.Skills = slices.DeleteFunc(slices.Clone(known), func(d *modelskill.Definition) bool { return d.ID == parityMasterySkill })
	unskilled.Situation = &creaturestat.PlayerSituation{}
	plain, _, err := creaturestat.NewPlainPlayer(unskilled)
	if err != nil {
		t.Fatalf("NewPlainPlayer without the masteries: %v", err)
	}
	if got := creaturestat.PlayerPDef(plain.Chain, plain.Facts, nil); got >= standing.PDef {
		t.Fatalf("P.Def. without the heavy armor mastery = %v, want below %v", got, standing.PDef)
	}
	// The gear's enchants, the masteries gated on it and the grade penalty must
	// all be at work, or agreeing says little.
	if want := !expertise; (live.WeaponGradePenalty() && live.ArmorGradePenalty() > 0) != want {
		t.Fatalf("grade penalties on = %v, want %v", !want, want)
	}

	// Without a situation no condition can be asked, and each modifier that
	// carries one is reported.
	_, unevaluated, err := creaturestat.NewPlainPlayer(input)
	if err != nil {
		t.Fatalf("NewPlainPlayer without a situation: %v", err)
	}
	if len(unevaluated) != 5 {
		t.Fatalf("unevaluated modifiers without a situation = %d, want the 5 gated ones", len(unevaluated))
	}

	onPlayerRead(t, srv, objID, func() { live.SetHP(live.ResourceValues().MaxHP * 0.3) })
	hurt := compare("at low HP")
	if hurt.PAtk <= standing.PAtk {
		t.Fatalf("P.Atk. at low HP = %v, want above %v", hurt.PAtk, standing.PAtk)
	}

	const buffTime = 600
	onPlayerRead(t, srv, objID, func() {
		holder, ok := obj.(interface {
			effect.Actor
			EffectList() *effect.List
		})
		if !ok {
			t.Error("player cannot hold effects")
			return
		}
		effect.Apply(holder, holder, effect.Skill{ID: parityBuffSkill, Level: 1, SkillType: "BUFF"},
			[]modelskill.EffectTemplate{{Name: "Buff", Time: buffTime, Funcs: parityBuffFuncs()}})
	})
	buffFuncs, err := modbuild.StatFuncs(modbuild.OwnerSkill(modelskill.Ref{ID: parityBuffSkill, Level: 1}), parityBuffFuncs(), nil)
	if err != nil {
		t.Fatalf("buff funcs: %v", err)
	}
	input.Effects = []modifier.Mod[modbuild.Owner](buffFuncs)
	buffed := compare("buffed")
	if buffed.MAtk <= hurt.MAtk {
		t.Fatalf("M.Atk. buffed = %v, want above %v", buffed.MAtk, hurt.MAtk)
	}

	onPlayerRead(t, srv, objID, func() { live.MountPet(parityStriderNPC, 0, parityMountLevel) })
	input.Mount = strider
	riding := compare("on a strider")
	if riding.RunSpeed == buffed.RunSpeed {
		t.Fatalf("strider rider's run speed = %v, want it off the mount's", riding.RunSpeed)
	}

	onPlayerRead(t, srv, objID, func() { live.MountPet(parityWyvernNPC, 1, parityMountLevel) })
	input.Mount = wyvern
	flown := compare("on a wyvern")
	if flown.AtkSpd != 300 {
		t.Fatalf("wyvern rider's attack speed = %d, want 300", flown.AtkSpd)
	}
}

// onPlayerRead runs fn on the player's queue and waits for it.
func onPlayerRead(t *testing.T, srv *gameservertest.Server, objID int32, fn func()) {
	t.Helper()
	done := make(chan struct{})
	if !srv.PlayerQueue(t, objID).Post(func() {
		defer close(done)
		fn()
	}) {
		t.Fatal("player queue is closed")
	}
	<-done
}

func TestPlainNPCStatsMatchServer(t *testing.T) {
	t.Parallel()
	srv := gameservertest.Boot(t)
	defs := paritySkills()
	tmpl := &npc.Template{
		ID: 29901, Type: "Monster", Name: "Parity", Level: 43,
		STR: 60, CON: 57, DEX: 73, INT: 76, WIT: 70, MEN: 80,
		HPMax: 1837, MPMax: 411, HPRegen: 7.5, MPRegen: 2.7,
		PAtk: 217, PDef: 148, MAtk: 133, MDef: 111, CritRate: 4, AtkSpd: 253, RunSpeed: 160, WalkSpeed: 55,
		Passives: []modelskill.Ref{{ID: parityBodySkill, Level: 1}, {ID: parityMoveSkill, Level: 1}},
	}
	h, _ := srv.SpawnCastingHostileNPC(t, tmpl, modelskill.NewTable(defs))

	var passives []*modelskill.Definition
	for _, ref := range tmpl.Passives {
		for i := range defs {
			if defs[i].ID == ref.ID {
				passives = append(passives, &defs[i])
			}
		}
	}
	n, unevaluated, err := creaturestat.NewPlainNPC(creaturestat.NPCInput{
		Numbers: creaturestat.NPCNumbers{
			MaxHP: tmpl.HPMax, MaxMP: tmpl.MPMax, HPRegen: tmpl.HPRegen, MPRegen: tmpl.MPRegen,
			PAtk: tmpl.PAtk, PDef: tmpl.PDef, MAtk: tmpl.MAtk, MDef: tmpl.MDef,
			CritRate: tmpl.CritRate, AttackSpeed: tmpl.AtkSpd, RunSpeed: tmpl.RunSpeed, WalkSpeed: tmpl.WalkSpeed,
		},
		Level: tmpl.Level,
		STR:   tmpl.STR, CON: tmpl.CON, DEX: tmpl.DEX, INT: tmpl.INT, WIT: tmpl.WIT, MEN: tmpl.MEN,
		Passives: passives,
		Situation: &creaturestat.NPCSituation{
			Situation:  creaturestat.Situation{HPRatio: 1, MPRatio: 1, Running: true},
			TemplateID: tmpl.ID,
		},
	})
	if err != nil {
		t.Fatalf("NewPlainNPC: %v", err)
	}
	if len(unevaluated) != 0 {
		t.Fatalf("%d modifiers unevaluated with a situation", len(unevaluated))
	}

	type sheet struct {
		PAtk, PDef, MAtk, MDef, MCritRate, MaxHP, MaxMP float64
		Evasion, AtkSpd, CastSpd, RunSpeed              int
	}
	r, f := n.Chain, n.Facts
	plain := sheet{
		PAtk: creaturestat.NPCPAtk(r, f, nil), PDef: creaturestat.NPCPDef(r, f, 1, nil),
		MAtk: creaturestat.NPCMAtk(r, f, nil, nil), MDef: creaturestat.NPCMDef(r, f, 1, nil, nil),
		MCritRate: creaturestat.NPCMagicCriticalRate(r, f, nil, nil),
		MaxHP:     creaturestat.NPCMaxHP(r, f), MaxMP: creaturestat.NPCMaxMP(r, f),
		Evasion: creaturestat.NPCEvasion(r, f, nil), AtkSpd: creaturestat.NPCAttackSpeed(r, f),
		CastSpd: creaturestat.NPCMagicAttackSpeed(r, f), RunSpeed: creaturestat.NPCRunSpeed(r, f),
	}
	server := sheet{
		PAtk: h.PAtk(), PDef: h.PDef(), MAtk: h.MAtk(), MDef: h.MDef(),
		MCritRate: h.MagicCriticalRate(), MaxHP: h.MaxHPValue(), MaxMP: h.MaxMPValue(),
		Evasion: h.Evasion(), AtkSpd: h.AttackSpeed(), CastSpd: h.MagicAttackSpeed(), RunSpeed: h.RunSpeed(),
	}
	if plain != server {
		t.Fatalf("plain stats differ from the server's\nplain  %+v\nserver %+v", plain, server)
	}
}
