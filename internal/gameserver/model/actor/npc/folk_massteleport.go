package npc

import "time"

// MassTeleportPending reports whether this mass gatekeeper's teleport is
// armed.
func (f *Folk) MassTeleportPending() bool { return f.massTeleport.Load() }

// ArmMassTeleport arms this mass gatekeeper's teleport, unless one is
// pending: oust runs on the NPC's queue delay from now, after which a new
// one can be armed. It reports whether it armed one.
func (f *Folk) ArmMassTeleport(delay time.Duration, oust func()) bool {
	if f.queue == nil || !f.massTeleport.CompareAndSwap(false, true) {
		return false
	}
	f.queue.After(delay, func() {
		oust()
		f.massTeleport.Store(false)
	})
	return true
}
