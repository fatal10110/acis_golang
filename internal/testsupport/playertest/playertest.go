// Package playertest assembles live characters for core tests, which reach
// player.Character without a server. Every collaborator the assembly requires
// is an explicit fake here: a world of its own, open terrain, no zone, no
// party, clan or siege, and nothing listening. A test replaces the ones it is
// about. Behavior suites take their players from gameservertest.Boot instead.
package playertest

import (
	"math"
	"time"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cubic"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/party"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/task"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/item"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// Assemble makes c a live character over the package's fakes, with an empty
// class template and an empty inventory, as adjust changes them; a nil adjust
// changes nothing. It panics when the assembly is refused, which takes an
// adjust that removed something required.
func Assemble(c *player.Character, adjust func(a *player.Assembly)) {
	nobody := bystander{Character: c}
	levels, err := player.NewLevelTable(map[int]player.Level{1: {}})
	if err != nil {
		panic(err)
	}
	a := player.Assembly{
		Runtime: player.Runtime{
			World:         world.New(),
			LOS:           openGeo{},
			Zones:         noZones{},
			Social:        loner{},
			HallFunctions: nobody,
			Sieges:        nobody,
			Seals:         nobody,
			Festival:      nobody,
			PartyLoot:     nobody,
			Tutorial:      nobody,
			Deaths:        nobody,
			ScriptRuns:    new(player.ScriptRuns),
			Mounts:        noMounts{},
			MountData:     noMounts{},
			Skills:        noSkills{},
			Levels:        levels,
			Rules:         player.NewRuleBook(player.Rules{}),
			ItemDrops:     splitDrops{},
		},
		Template:     &player.Template{},
		Inventory:    itemcontainer.NewPlayerInventory(c.ID, item.NewTable(nil)),
		Queue:        sim.NewInline(time.Unix(0, 0)).NewQueue("player"),
		Geo:          openGeo{},
		WaterSurface: func(location.Location) (int, bool) { return 0, false },
		Effects:      effect.Env{Activity: task.NewEffects()},
		Holder:       nobody,
		Cast:         idleCast{},
		Cubics:       idleCubics{bystander: nobody},
		Scripts:      player.ScriptRules{Class: noScripts{}, Clan: noScripts{}, Gear: noScripts{}, Skills: noScripts{}},
	}
	if adjust != nil {
		adjust(&a)
	}
	if err := c.Assemble(a); err != nil {
		panic(err)
	}
}

// Listened is a Holder of c whose events reach sink.
func Listened(c *player.Character, sink event.Sink) player.Holder {
	return listened{bystander: bystander{Character: c}, sink: sink}
}

type listened struct {
	bystander
	sink event.Sink
}

func (l listened) Emit(e event.Event) { l.sink.Emit(e) }

// bystander holds a character nobody listens to, in a world with no siege,
// seal, festival, hall function or party.
type bystander struct{ *player.Character }

func (bystander) Emit(event.Event)            {}
func (bystander) IntentionFinalTarget() int32 { return 0 }

func (bystander) Level(int32, int) int { return 0 }

func (bystander) AttackerAt(int32, int, int, int) bool { return false }

func (bystander) DefenderAt(int32, int, int, int) bool { return false }

func (bystander) SameSideAt(int32, int32, int, int, int) bool { return false }

func (bystander) StrifeForbidsSummoning(int32) bool { return false }

func (bystander) IsParticipant(int32) bool                                                   { return false }
func (bystander) TutorialEvent(*player.Character, player.TutorialEvent)                      {}
func (bystander) PlayableDied(*player.Character, attackable.Combatant, attackable.Combatant) {}
func (bystander) LootForParty(int32, int32, int, bool, party.LootOrigin) bool                { return false }

// openGeo is terrain with no wall, floor or cover.
type openGeo struct{}

func (openGeo) CanMove(int, int, int, int, int, int) bool { return true }

// Height answers the probe height itself, clamped to the int16 range a
// geodata height holds.
func (openGeo) Height(_, _, z int) int16 {
	if z > math.MaxInt16 {
		return math.MaxInt16
	}
	if z < math.MinInt16 {
		return math.MinInt16
	}
	return int16(z)
}

func (openGeo) FindPath(_, _ location.Location) ([]location.Location, bool) {
	return nil, false
}

func (openGeo) ValidLocation(_, _, _, tx, ty, tz int) location.Location {
	return location.Location{X: tx, Y: ty, Z: tz}
}
func (openGeo) CanFly(int, int, int, float64, int, int, int) bool { return true }
func (openGeo) ValidFlyLocation(_, _, _ int, _ float64, tx, ty, tz int) location.Location {
	return location.Location{X: tx, Y: ty, Z: tz}
}
func (openGeo) Walkable(int, int, int) bool { return true }
func (openGeo) CanSeeActor(int, int, int, float64, int, int, int, float64) bool {
	return true
}

var _ move.Geo = openGeo{}

// noZones is a world with no zone.
type noZones struct{}

func (noZones) EffectRangeInPeaceZone(int, int, int, int, int, int) bool { return false }
func (noZones) MotherTreeBonus(int, int, int) (hp, mp int, ok bool)      { return 0, 0, false }

// loner is in no party and no clan.
type loner struct{}

func (loner) InParty(int32) bool                     { return false }
func (loner) SameParty(int32, int32) bool            { return false }
func (loner) PartyMembers(int32) []*player.Character { return nil }
func (loner) Party(int32) (player.Party, bool)       { return nil, false }
func (loner) SameChannel(int32, int32) bool          { return false }
func (loner) Channel(int32) (*player.Character, [][]*player.Character, bool) {
	return nil, nil, false
}
func (loner) AllyID(int32) int32                               { return 0 }
func (loner) ClanLeaderID(int32) int32                         { return 0 }
func (loner) AtWar(int32, int32) bool                          { return false }
func (loner) InAcademy(int32, int32) bool                      { return false }
func (loner) ClanCastleID(int32) int32                         { return 0 }
func (loner) ClanHallID(int32) int32                           { return 0 }
func (loner) ClanLevel(int32) int                              { return 0 }
func (loner) Mentors(int32, int32) (sponsor, apprentice int32) { return 0, 0 }
func (loner) ClanHeadquarters(int32) (x, y, z int, ok bool)    { return 0, 0, 0, false }

// noMounts knows no mount.
type noMounts struct{}

func (noMounts) CollisionBody(int32) (radius, height float64, ok bool) { return 0, 0, false }
func (noMounts) MountData(int32, int) (player.MountData, bool)         { return player.MountData{}, false }

// noSkills defines no skill, so worn equipment grants nothing.
type noSkills struct{}

func (noSkills) Definition(modelskill.Ref) (*modelskill.Definition, bool) { return nil, false }
func (noSkills) RestoreEquippedItemStats(*player.Character, *itemcontainer.Inventory) error {
	return nil
}

// splitDrops creates non-stackable items one instance each.
type splitDrops struct{}

func (splitDrops) MultipleItemDrop() bool { return true }

// idleCast has no cast in flight.
type idleCast struct{}

func (idleCast) CastingNow() bool          { return false }
func (idleCast) CurrentSkillIsMagic() bool { return false }
func (idleCast) CanAbortCast() bool        { return false }
func (idleCast) InterruptCast()            {}
func (idleCast) StopCast()                 {}
func (idleCast) InterruptCastOnDamage(float64, int, func(float64) float64, int, bool) bool {
	return false
}

// idleCubics gives a character's cubics nothing to act on.
type idleCubics struct{ bystander }

func (idleCubics) Detached() bool                                 { return false }
func (idleCubics) InAttackStance() bool                           { return false }
func (idleCubics) PickEnemy([]int, int) (int, cubic.Target, bool) { return 0, nil, false }
func (idleCubics) PickHealTarget() (cubic.Target, bool)           { return nil, false }
func (idleCubics) Definition(modelskill.Ref) (*modelskill.Definition, bool) {
	return nil, false
}
func (idleCubics) Heal(*modelskill.Definition, cubic.Target) {}
func (idleCubics) ReadyStrike(*modelskill.Definition, int, cubic.Target) func() {
	return func() {}
}

// noScripts carries out nothing a script asks.
type noScripts struct{}

func (noScripts) ChangeClass(int)                 {}
func (noScripts) SetBaseClass(int)                {}
func (noScripts) MakeNoble()                      {}
func (noScripts) AddReputation(int)               {}
func (noScripts) TakeOff(int32)                   {}
func (noScripts) CallSkill(int32, modelskill.Ref) {}
