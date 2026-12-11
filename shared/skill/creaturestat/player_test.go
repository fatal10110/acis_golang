package creaturestat_test

import (
	"math"
	"testing"

	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/skill/conditions"
	"github.com/fatal10110/acis_golang/shared/skill/creaturestat"
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// playerFake is a player's facts, set field by field.
type playerFake struct {
	fakeActor

	tmpl      creaturestat.PlayerTemplate
	noTmpl    bool
	level     int
	mount     creaturestat.PlayerMount
	mounted   bool
	weapon    *item.Template
	worn      map[int]*item.Template
	weaponPen bool
	armorPen  int
	swamp     int32
	weightMul float64
}

func (p *playerFake) Template() (creaturestat.PlayerTemplate, bool) { return p.tmpl, !p.noTmpl }
func (p *playerFake) CharacterLevel() int                           { return p.level }
func (p *playerFake) Mount() (creaturestat.PlayerMount, bool)       { return p.mount, p.mounted }
func (p *playerFake) Weapon() *item.Template                        { return p.weapon }
func (p *playerFake) Wears(slot int) bool {
	_, ok := p.worn[slot]
	return ok
}
func (p *playerFake) ChestItem() *item.Template      { return p.worn[funcs.SlotChest] }
func (p *playerFake) WeaponGradePenalty() bool       { return p.weaponPen }
func (p *playerFake) ArmorGradePenalty() int         { return p.armorPen }
func (p *playerFake) SwampMoveBonus() int32          { return p.swamp }
func (p *playerFake) WeightSpeedMultiplier() float64 { return p.weightMul }

var _ creaturestat.PlayerFacts = (*playerFake)(nil)

// recorded is the arguments of one chain run.
type recorded struct {
	s      stat.Stat
	actor  stat.Actor
	base   float64
	target conditions.Actor
	skill  conditions.Skill
}

// recordingChain adds add to every base and records what it was asked.
type recordingChain struct {
	add   float64
	calls []recorded
}

func (r *recordingChain) Calc(s stat.Stat, actor stat.Actor, base float64, target conditions.Actor, skill conditions.Skill) float64 {
	r.calls = append(r.calls, recorded{s, actor, base, target, skill})
	return base + r.add
}

// plainChain returns every base unchanged, without recording.
type plainChain struct{}

func (plainChain) Calc(_ stat.Stat, _ stat.Actor, base float64, _ conditions.Actor, _ conditions.Skill) float64 {
	return base
}

type namedTarget struct{ conditions.Actor }

type namedSkill struct{ conditions.Skill }

func newPlayerFake() *playerFake {
	return &playerFake{
		tmpl: creaturestat.PlayerTemplate{
			STR: 40, CON: 43, DEX: 30, INT: 21, WIT: 11, MEN: 25,
			PAtk: 11, PDef: 22, MAtk: 33, MDef: 44,
			RunSpeed: 120, WalkSpeed: 80, SwimSpeed: 50,
			HPRegen: []float64{1, 2, 3}, MPRegen: []float64{4, 5, 6}, CPRegen: []float64{7, 8, 9},
		},
		level:     3,
		weightMul: 1,
	}
}

func weaponTemplate(kind item.WeaponType, sets map[string]float64) *item.Template {
	t := &item.Template{Kind: item.KindWeapon, Weapon: &item.WeaponDetail{Type: kind}}
	for name, v := range sets {
		// A non-set modifier of the same stat ahead of it is not the base.
		t.Modifiers = append(t.Modifiers,
			item.StatModifier{Stat: name, Op: item.FuncAdd, Value: 1000},
			item.StatModifier{Stat: name, Op: item.FuncSet, Value: v})
	}
	return t
}

func strider(level int, hungry bool) creaturestat.PlayerMount {
	return creaturestat.PlayerMount{
		Kind: creaturestat.PlayerMountStrider, Level: level, Hungry: hungry,
		RunSpeed: 200, FlySpeed: 300, SwimSpeed: 100, AtkSpd: 278, PAtk: 400, MAtk: 600,
	}
}

func wyvern(level int, hungry bool) creaturestat.PlayerMount {
	m := strider(level, hungry)
	m.Kind = creaturestat.PlayerMountWyvern
	return m
}

func TestPlayerAttackBases(t *testing.T) {
	target, skill := namedTarget{}, namedSkill{}
	f := newPlayerFake()
	f.weapon = weaponTemplate(item.WeaponSword, map[string]float64{"pAtk": 70, "mAtk": 50, "pAtkSpd": 325, "rCrit": 8})

	r := &recordingChain{add: 0.75}
	if got := creaturestat.PlayerPAtk(r, f, target); got != 70 {
		t.Errorf("PAtk = %v, want 70 (weapon value, truncated)", got)
	}
	if got := creaturestat.PlayerMAtk(r, f, target, skill); got != 50 {
		t.Errorf("MAtk = %v, want 50", got)
	}
	if got := creaturestat.PlayerPDef(r, f, target); got != 22 {
		t.Errorf("PDef = %v, want 22", got)
	}
	if got := creaturestat.PlayerMDef(r, f, target, skill); got != 44 {
		t.Errorf("MDef = %v, want 44", got)
	}
	want := []recorded{
		{stat.PowerAttack, f, 70, target, nil},
		{stat.MagicAttack, f, 50, target, skill},
		{stat.PowerDefence, f, 22, target, nil},
		{stat.MagicDefence, f, 44, target, skill},
	}
	for i, w := range want {
		if r.calls[i] != w {
			t.Errorf("call %d = %+v, want %+v", i, r.calls[i], w)
		}
	}

	// No weapon value: the class template's, or one without a template.
	f.weapon = nil
	if got := creaturestat.PlayerPAtk(plainChain{}, f, nil); got != 11 {
		t.Errorf("bare PAtk = %v, want 11", got)
	}
	if got := creaturestat.PlayerMAtk(plainChain{}, f, nil, nil); got != 33 {
		t.Errorf("bare MAtk = %v, want 33", got)
	}
	f.noTmpl = true
	for name, got := range map[string]float64{
		"PAtk": creaturestat.PlayerPAtk(plainChain{}, f, nil),
		"MAtk": creaturestat.PlayerMAtk(plainChain{}, f, nil, nil),
		"PDef": creaturestat.PlayerPDef(plainChain{}, f, nil),
		"MDef": creaturestat.PlayerMDef(plainChain{}, f, nil, nil),
	} {
		if got != 1 {
			t.Errorf("%s without a template = %v, want 1", name, got)
		}
	}
}

// A rider attacks from its mount against no target and for no skill. A mount
// five or more levels above its rider lends less.
func TestPlayerMountedAttack(t *testing.T) {
	for _, tc := range []struct {
		mountLevel   int
		pAtk, mAtk   float64
		run, swim    int
		hungry       bool
		wantRun      int
		wantSwimming int
	}{
		{mountLevel: 7, pAtk: 400, mAtk: 600, wantRun: 200, wantSwimming: 100},
		{mountLevel: 8, pAtk: 200, mAtk: 300, wantRun: 200, wantSwimming: 100},
		{mountLevel: 12, pAtk: 120, mAtk: 180, wantRun: 200, wantSwimming: 100},
		{mountLevel: 13, pAtk: 100, mAtk: 150, wantRun: 100, wantSwimming: 50},
		{mountLevel: 13, hungry: true, pAtk: 100, mAtk: 150, wantRun: 50, wantSwimming: 25},
	} {
		f := newPlayerFake()
		f.mount, f.mounted = strider(tc.mountLevel, tc.hungry), true
		r := &recordingChain{}
		if got := creaturestat.PlayerPAtk(r, f, namedTarget{}); got != tc.pAtk {
			t.Errorf("mount level %d: PAtk = %v, want %v", tc.mountLevel, got, tc.pAtk)
		}
		if got := creaturestat.PlayerMAtk(r, f, namedTarget{}, namedSkill{}); got != tc.mAtk {
			t.Errorf("mount level %d: MAtk = %v, want %v", tc.mountLevel, got, tc.mAtk)
		}
		for _, call := range r.calls {
			if call.target != nil || call.skill != nil {
				t.Errorf("mount level %d: %v run with target %v, skill %v, want neither", tc.mountLevel, call.s, call.target, call.skill)
			}
		}
		if got := creaturestat.PlayerBaseRunSpeed(f); got != tc.wantRun {
			t.Errorf("mount level %d: base run = %d, want %d", tc.mountLevel, got, tc.wantRun)
		}
		if got := creaturestat.PlayerBaseSwimSpeed(f); got != tc.wantSwimming {
			t.Errorf("mount level %d: base swim = %d, want %d", tc.mountLevel, got, tc.wantSwimming)
		}
		if got := creaturestat.PlayerBaseWalkSpeed(f); got != 80 {
			t.Errorf("mount level %d: base walk = %d, want the template's 80", tc.mountLevel, got)
		}
	}

	f := newPlayerFake()
	f.mount, f.mounted = wyvern(3, false), true
	if got := creaturestat.PlayerBaseRunSpeed(f); got != 300 {
		t.Errorf("wyvern base run = %d, want its fly speed 300", got)
	}
}

func TestPlayerAttackSpeed(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mount   creaturestat.PlayerMount
		mounted bool
		want    int
		chain   bool
	}{
		{name: "weapon", want: 325 + 7, chain: true},
		{name: "wyvern", mount: wyvern(3, false), mounted: true, want: 300},
		{name: "hungry wyvern", mount: wyvern(3, true), mounted: true, want: 150},
		{name: "strider", mount: strider(3, false), mounted: true, want: 278 + 7, chain: true},
		{name: "hungry strider", mount: strider(3, true), mounted: true, want: 139 + 7, chain: true},
		{name: "other mount", mount: creaturestat.PlayerMount{Level: 3}, mounted: true, want: 325 + 7, chain: true},
	} {
		f := newPlayerFake()
		f.weapon = weaponTemplate(item.WeaponSword, map[string]float64{"pAtkSpd": 325})
		f.mount, f.mounted = tc.mount, tc.mounted
		r := &recordingChain{add: 7}
		if got := creaturestat.PlayerAttackSpeed(r, f); got != tc.want {
			t.Errorf("%s: attack speed = %d, want %d", tc.name, got, tc.want)
		}
		if ran := len(r.calls) > 0; ran != tc.chain {
			t.Errorf("%s: chain ran = %v, want %v", tc.name, ran, tc.chain)
		}
	}
	if got := creaturestat.PlayerAttackSpeed(plainChain{}, newPlayerFake()); got != 300 {
		t.Errorf("unarmed attack speed = %d, want 300", got)
	}
}

// The armor grade penalty cuts cast and move speed before the chain and
// evasion after it; the weapon grade penalty costs 20 accuracy after it.
func TestPlayerGradePenalties(t *testing.T) {
	f := newPlayerFake()
	f.armorPen, f.weaponPen = 2, true
	cut := math.Pow(0.84, 2)

	r := &recordingChain{add: 100}
	if got, want := creaturestat.PlayerCastSpeed(r, f), int(float64(333*cut)+100); got != want {
		t.Errorf("cast speed = %d, want %d", got, want)
	}
	if got, want := creaturestat.PlayerRunSpeed(r, f), float64(float32(float64(float32(float64(120*cut)))+100)); got != want {
		t.Errorf("run speed = %v, want %v", got, want)
	}
	if got := creaturestat.PlayerEvasion(r, f, nil); got != 96 {
		t.Errorf("evasion = %d, want 96", got)
	}
	if got := creaturestat.PlayerAccuracy(r, f); got != 80 {
		t.Errorf("accuracy = %d, want 80", got)
	}
	for i, base := range []float64{333 * cut, float64(float32(120 * cut)), 0, 0} {
		if r.calls[i].base != base {
			t.Errorf("%v base = %v, want %v", r.calls[i].s, r.calls[i].base, base)
		}
	}

	f.mount, f.mounted = strider(3, true), true
	r = &recordingChain{}
	creaturestat.PlayerCastSpeed(r, f)
	if want := 333.0 / 2 * cut; r.calls[0].base != want {
		t.Errorf("hungry mount cast speed base = %v, want %v", r.calls[0].base, want)
	}

	f.noTmpl, f.level = true, 0
	if got := creaturestat.PlayerEvasion(r, f, nil); got != 0 {
		t.Errorf("evasion without a template = %d, want the unclamped level 0", got)
	}
}

func TestPlayerMoveSpeed(t *testing.T) {
	f := newPlayerFake()
	f.swamp, f.weightMul = -50, 0.5
	for name, got := range map[string][2]float64{
		"run":  {creaturestat.PlayerRunSpeed(plainChain{}, f), 30},
		"walk": {creaturestat.PlayerWalkSpeed(plainChain{}, f), 20},
		"swim": {creaturestat.PlayerSwimSpeed(plainChain{}, f), 12.5},
	} {
		if got[0] != got[1] {
			t.Errorf("%s speed = %v, want %v", name, got[0], got[1])
		}
	}
	f.noTmpl = true
	f.mount, f.mounted = strider(3, false), true
	r := &recordingChain{add: 1}
	if got := creaturestat.PlayerRunSpeed(r, f); got != 0 || len(r.calls) != 0 {
		t.Errorf("run speed without a template = %v after %d chain runs, want 0 and none", got, len(r.calls))
	}
}

func TestPlayerOutputSteps(t *testing.T) {
	f := newPlayerFake()
	r := &recordingChain{add: 0.9}
	if got := creaturestat.PlayerCriticalRate(&recordingChain{add: 9000}, f, nil); got != 500 {
		t.Errorf("critical rate = %v, want the cap 500", got)
	}
	if got := creaturestat.PlayerCriticalRate(r, f, nil); got != 4 {
		t.Errorf("unarmed critical rate = %v, want 4", got)
	}
	if got := creaturestat.PlayerMagicCriticalRate(r, f, nil, nil); got != 8.9 {
		t.Errorf("magic critical rate = %v, want 8.9 untruncated", got)
	}
	f.weapon = weaponTemplate(item.WeaponBow, nil)
	for name, got := range map[string][2]int{
		"bow range":    {creaturestat.PlayerAttackRange(r, f), 500},
		"pole angle":   {creaturestat.PlayerPoleAttackAngle(r, f), 120},
		"targets":      {creaturestat.PlayerAttackCountMax(&recordingChain{add: 3.9}, f), 3},
		"shield angle": {creaturestat.PlayerShieldDefenceAngle(r, f), 120},
		"storage":      {creaturestat.PlayerStorageBonus(&recordingChain{add: 12.9}, f, stat.WhLim), 12},
		"fall":         {creaturestat.PlayerFallDamage(r, f, 55), 55},
	} {
		if got[0] != got[1] {
			t.Errorf("%s = %d, want %d", name, got[0], got[1])
		}
	}
	if got := creaturestat.PlayerWeightAllowance(r, f, nil); got != 0.9 {
		t.Errorf("weight allowance = %v, want 0.9 untruncated", got)
	}
	f.weapon = weaponTemplate(item.WeaponPole, nil)
	if got := creaturestat.PlayerAttackRange(plainChain{}, f); got != 66 {
		t.Errorf("pole range = %d, want 66", got)
	}
	f.weapon = nil
	if got := creaturestat.PlayerAttackRange(plainChain{}, f); got != 40 {
		t.Errorf("unarmed range = %d, want 40", got)
	}
}

func TestPlayerResources(t *testing.T) {
	f := newPlayerFake()
	r := &recordingChain{add: 0.5}
	for name, got := range map[string][2]float64{
		"max HP":   {creaturestat.PlayerMaxHP(r, f, 100.25), 100},
		"max MP":   {creaturestat.PlayerMaxMP(r, f, 50.75), 51},
		"max CP":   {creaturestat.PlayerMaxCP(r, f, 10), 10},
		"HP regen": {creaturestat.PlayerHPRegen(r, f, 2), 6.5},
		"MP regen": {creaturestat.PlayerMPRegen(r, f, 2), 12.5},
		"CP regen": {creaturestat.PlayerCPRegen(r, f, 2), 18.5},
	} {
		if got[0] != got[1] {
			t.Errorf("%s = %v, want %v", name, got[0], got[1])
		}
	}
	f.level = 4 // past the tables
	if got := creaturestat.PlayerHPRegen(r, f, 2); got != 0.5 {
		t.Errorf("HP regen past the table = %v, want the chain over 0", got)
	}
	f.noTmpl = true
	r = &recordingChain{add: 0.5}
	if got := creaturestat.PlayerMaxHP(r, f, 100.25); got != 100 || len(r.calls) != 0 {
		t.Errorf("max HP without a template = %v after %d chain runs, want 100 and none", got, len(r.calls))
	}
	if got := creaturestat.PlayerMPRegen(r, f, 2); got != 0.5 {
		t.Errorf("MP regen without a template = %v, want the chain over 0", got)
	}
}

func TestPlayerWeightLimitAndAttributes(t *testing.T) {
	f := newPlayerFake()
	// CON 43 gives 1.03^43 * the base table, so compare against the base
	// the chain was handed.
	r := &recordingChain{add: 0.9}
	self := namedTarget{}
	got := creaturestat.PlayerWeightLimit(r, f, 2, self)
	if r.calls[0].target != self || r.calls[0].s != stat.WeightLimit {
		t.Fatalf("weight limit run = %+v, want WeightLimit against self", r.calls[0])
	}
	if want := int(r.calls[0].base + 0.9); got != want || r.calls[0].base <= 69000 {
		t.Errorf("weight limit = %d (base %v), want %d from a base above 69000", got, r.calls[0].base, want)
	}

	for st, base := range map[stat.Stat]int{
		stat.StatSTR: 40, stat.StatCON: 43, stat.StatDEX: 30,
		stat.StatINT: 21, stat.StatWIT: 11, stat.StatMEN: 25,
	} {
		if got := creaturestat.PlayerAttribute(&recordingChain{add: 1.9}, f, st); got != base+1 {
			t.Errorf("attribute %v = %d, want %d", st, got, base+1)
		}
	}
	if creaturestat.PlayerLevel(0) != 1 || creaturestat.PlayerLevel(40) != 40 {
		t.Error("PlayerLevel must hold a level at one or more")
	}
	if got := creaturestat.PlayerLevelMod(0); got != 0.9 {
		t.Errorf("PlayerLevelMod(0) = %v, want 0.9", got)
	}
}

// A full-body piece sits in the chest slot and counts as both; formal wear
// sits there too and counts as a chest piece only.
func TestPlayerEquippedSlots(t *testing.T) {
	f := newPlayerFake()
	f.worn = map[int]*item.Template{funcs.SlotChest: {Kind: item.KindArmor, Slot: item.SlotFullArmor}}
	if !creaturestat.PlayerHasEquipped(f, funcs.FullBodyArmor) || !creaturestat.PlayerHasEquipped(f, funcs.SlotChest) {
		t.Error("full-body armor must count as chest and as full body")
	}
	if creaturestat.PlayerHasEquipped(f, funcs.SlotLegs|funcs.SlotHead) {
		t.Error("empty legs and head reported equipped")
	}
	f.worn[funcs.SlotChest] = &item.Template{Kind: item.KindArmor, Slot: item.SlotAllDress}
	if creaturestat.PlayerHasEquipped(f, funcs.FullBodyArmor) || !creaturestat.PlayerHasEquipped(f, funcs.SlotChest) {
		t.Error("formal wear must count as chest only")
	}
	// An item with no known template still occupies its slot.
	f.worn = map[int]*item.Template{funcs.SlotREar: nil, funcs.SlotChest: nil}
	if !creaturestat.PlayerHasEquipped(f, funcs.SlotLEar|funcs.SlotREar) || creaturestat.PlayerHasEquipped(f, funcs.FullBodyArmor) {
		t.Error("an unknown item must occupy its slot without being full body")
	}

	if creaturestat.PlayerHasWeapon(nil) || creaturestat.PlayerHasWeapon(&item.Template{Kind: item.KindArmor}) {
		t.Error("no weapon held")
	}
	if !creaturestat.PlayerHasWeapon(&item.Template{Kind: item.KindWeapon}) {
		t.Error("weapon held")
	}
}

func TestPlayerFinalsDoNotAllocate(t *testing.T) {
	f := newPlayerFake()
	f.weapon = weaponTemplate(item.WeaponSword, map[string]float64{"pAtk": 70})
	f.worn = map[int]*item.Template{funcs.SlotChest: {Kind: item.KindArmor, Slot: item.SlotFullArmor}}
	r := plainChain{}
	if n := testing.AllocsPerRun(100, func() {
		creaturestat.PlayerPAtk(r, f, nil)
		creaturestat.PlayerMAtk(r, f, nil, nil)
		creaturestat.PlayerAttackSpeed(r, f)
		creaturestat.PlayerCastSpeed(r, f)
		creaturestat.PlayerRunSpeed(r, f)
		creaturestat.PlayerEvasion(r, f, nil)
		creaturestat.PlayerWeightLimit(r, f, 1, nil)
		creaturestat.PlayerHasEquipped(f, funcs.FullBodyArmor)
	}); n != 0 {
		t.Errorf("finals allocate %v times, want 0", n)
	}
}
