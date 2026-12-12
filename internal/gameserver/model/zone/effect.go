package zone

import (
	"sync/atomic"

	zonedata "github.com/fatal10110/acis_golang/shared/model/zone"
)

// Effect is a zone that periodically applies skill effects to the
// occupants of its target scope, and marks players as being in danger.
type Effect struct {
	Zone
	// DefaultStatus is what Enabled started as; SetEnabled changes only
	// the latter.
	zonedata.EffectSettings

	enabled atomic.Bool
	pulsing atomic.Bool
}

// NewEffect builds an enabled effect zone with no skills, a 100 percent
// chance and a 30 second pulse starting at once, aimed at players; the
// loader overrides these from the zone's data settings before publishing it.
func NewEffect(id int, form Form) *Effect {
	z := &Effect{Zone: newZone(id, form), EffectSettings: zonedata.DefaultEffect()}
	z.enabled.Store(z.DefaultStatus)
	return z
}

// Core exposes the shared zone state.
func (z *Effect) Core() *Zone { return &z.Zone }

func (z *Effect) affects(a Actor) bool { return z.Target.Matches(a.Class()) }

func (z *Effect) enter(a Actor) {
	if z.pulsing.CompareAndSwap(false, true) {
		z.effects().StartPulse(z)
	}
	enterDanger(&z.Zone, a)
}

func (z *Effect) exit(a Actor) { exitDanger(&z.Zone, a) }

// Enabled reports whether the pulse currently applies its effects.
func (z *Effect) Enabled() bool {
	return z.enabled.Load()
}

// SetEnabled toggles whether the pulse applies its effects.
func (z *Effect) SetEnabled(v bool) {
	z.enabled.Store(v)
}

// PulseStopped resets the pulse latch; the effect task calls it when it
// shuts itself down, so the next entry can start a fresh pulse. It reports
// true, holding the latch again, when the zone still has occupants: one
// entered after the task's last look, and its entry found the latch still
// held, so the caller must start a fresh pulse for it.
func (z *Effect) PulseStopped() bool {
	z.pulsing.Store(false)
	return len(z.Occupants()) > 0 && z.pulsing.CompareAndSwap(false, true)
}
