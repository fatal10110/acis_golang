package player

import (
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/creature"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/cubic"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/move"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/itemcontainer"
	"github.com/fatal10110/acis_golang/internal/gameserver/sim"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/effect"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
	"github.com/fatal10110/acis_golang/shared/model/location"
	modelskill "github.com/fatal10110/acis_golang/shared/model/skill"
)

// SkillService resolves the skills a live character meets.
type SkillService interface {
	Definition(modelskill.Ref) (*modelskill.Definition, bool)
	// RestoreEquippedItemStats gives c what the equipment inv holds worn
	// grants: its stat functions, item skills and set bonuses.
	RestoreEquippedItemStats(c *Character, inv *itemcontainer.Inventory) error
}

// Holder is the object a live character belongs to and is embedded in. The
// world registers the character under it: the grid places and removes objects
// by identity, and only the holder observes and is rendered to others.
type Holder interface {
	// Sink receives the character's events.
	event.Sink
	world.Tracked
	IntentionSource
}

// Assembly is everything a restored Character needs to act in the live
// world. Every field is required but BaseTemplate.
type Assembly struct {
	Runtime

	// Template is the active class's template.
	Template *Template
	// BaseTemplate is the base class's template, whose body the character
	// keeps while a subclass is played. Nil, when the base class has no
	// template loaded, gives the character the active class's body.
	BaseTemplate *Template
	// Inventory holds the restored items.
	Inventory *itemcontainer.Inventory

	// Queue runs the character's work.
	Queue *sim.Queue
	// Geo and WaterSurface are what the character moves over: the geodata,
	// and the surface level of the water zone at a position, if it lies in
	// one.
	Geo          move.Geo
	WaterSurface func(location.Location) (level int, ok bool)
	// Effects is what the character's effects act through.
	Effects effect.Env

	Holder Holder
	// Cast is the character's cast controller, on Queue.
	Cast CastController
	// Cubics is what the character's cubics act through.
	Cubics cubic.Host
	// Scripts carry out the scripts' writes to the character.
	Scripts ScriptRules
}

// missing names the first required field a leaves out, or "" when every one
// is set.
func (a *Assembly) missing() string {
	for _, f := range []struct {
		name    string
		missing bool
	}{
		{"World", a.World == nil},
		{"LOS", a.LOS == nil},
		{"Zones", a.Zones == nil},
		{"Social", a.Social == nil},
		{"HallFunctions", a.HallFunctions == nil},
		{"Sieges", a.Sieges == nil},
		{"Seals", a.Seals == nil},
		{"Festival", a.Festival == nil},
		{"PartyLoot", a.PartyLoot == nil},
		{"Tutorial", a.Tutorial == nil},
		{"Deaths", a.Deaths == nil},
		{"ScriptRuns", a.ScriptRuns == nil},
		{"Mounts", a.Mounts == nil},
		{"MountData", a.MountData == nil},
		{"Skills", a.Skills == nil},
		{"Levels", a.Levels == nil},
		{"Rules", a.Rules == nil},
		{"ItemDrops", a.ItemDrops == nil},
		{"Template", a.Template == nil},
		{"Inventory", a.Inventory == nil},
		{"Queue", a.Queue == nil},
		{"Geo", a.Geo == nil},
		{"WaterSurface", a.WaterSurface == nil},
		{"Effects.Activity", a.Effects.Activity == nil},
		{"Holder", a.Holder == nil},
		{"Cast", a.Cast == nil},
		{"Cubics", a.Cubics == nil},
		{"Scripts.Class", a.Scripts.Class == nil},
		{"Scripts.Clan", a.Scripts.Clan == nil},
		{"Scripts.Gear", a.Scripts.Gear == nil},
		{"Scripts.Skills", a.Scripts.Skills == nil},
	} {
		if f.missing {
			return f.name
		}
	}
	return ""
}

// Assemble makes c, restored from its row, a live character over a: the one
// step between the two. It refuses an assembly that leaves a required field
// out, leaving c untouched. Call it once, before c is published into the
// world.
//
// Everything up to the holder is silent: the carried weight, the expertise
// penalty and the worn equipment's stats are worked out before anything
// receives c's events, so the first frames about c already carry them.
func (c *Character) Assemble(a Assembly) error {
	if name := a.missing(); name != "" {
		return errors.New("player: Assembly." + name + " is required")
	}
	c.attachRuntime(a.Template, a.Inventory)
	if a.BaseTemplate != nil {
		c.baseTemplate.Store(a.BaseTemplate)
	}
	// The characters row stores finalized max snapshots (Save writes
	// ResourceValues), but the vitals fields are raw calculator bases once a
	// template is attached — re-seed them from the class tables so the CON/MEN
	// finalize applies exactly once per login instead of compounding across
	// save→load cycles. Current HP/MP/CP stay as restored from the row.
	c.RestoreVitals(a.Template)
	c.configure(a.Runtime)
	// Restored rows leave the carried weight at 0. The penalty band waits
	// for the restored stats that move the weight limit.
	a.Inventory.UpdateWeight()
	c.RefreshExpertisePenalty()
	if err := a.Skills.RestoreEquippedItemStats(c, a.Inventory); err != nil {
		return fmt.Errorf("player: restore equipped item stats: %w", err)
	}

	// Read while c has no queue, the restored maxima are the ones known from
	// here on. A first read later would take them for a change and settle it
	// (noteMaxima), cutting the restored HP to a maximum the restored effects
	// have yet to raise.
	c.ResourceValues()

	x, y, z := c.Position()
	// A player swims while its zones hold it in water, not wherever the
	// water query finds it.
	live, err := creature.NewLive(location.Location{X: x, Y: y, Z: z}, c.MoveSpeed(), a.Geo, c,
		creature.WithEffects(effect.WithEnv(a.Effects)),
		creature.WithMovement(move.WithWaterSurface(a.WaterSurface), move.WithZoneSwim()))
	if err != nil {
		return fmt.Errorf("player: %w", err)
	}
	live.SetQueue(a.Queue)
	c.attach(live, a.Holder)
	c.stateMu.Lock()
	c.worldHandle = a.Holder
	c.stateMu.Unlock()
	c.setCastController(a.Cast)
	var aim IntentionSource = a.Holder
	c.intention.Store(&aim)
	c.cubics.SetHost(a.Cubics)
	c.scriptRules = a.Scripts
	return nil
}

// attachRuntime records the static template and restored inventory used by
// live combat and visibility code.
func (c *Character) attachRuntime(tmpl *Template, inv *itemcontainer.Inventory) {
	c.runtimeTemplate.Store(tmpl)
	c.inventory = inv
	if inv != nil {
		inv.SetLimiter(c)
	}
	if c.roll == nil {
		c.roll = rand.IntN
	}
}
