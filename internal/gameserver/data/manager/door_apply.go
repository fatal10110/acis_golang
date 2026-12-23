package manager

import "github.com/fatal10110/acis_golang/internal/gameserver/model/door"

// lockDoors takes doorMu to decide a door change, once no reload is
// replacing the doors.
func (w *WorldObjects) lockDoors() {
	w.doorMu.Lock()
	for w.reloading {
		w.reloaded.Wait()
	}
}

// unlockDoors releases doorMu and returns once the effects queued under it
// have run, and with them those of every change decided before.
func (w *WorldObjects) unlockDoors() {
	w.doorMu.Unlock()
	w.applyDoorEffects()
}

// applyDoorEffects runs the queued effects in the order they were decided,
// with doorMu released. An effect never changes a door: it would wait for
// itself.
func (w *WorldObjects) applyDoorEffects() {
	w.doorApplyMu.Lock()
	defer w.doorApplyMu.Unlock()
	w.doorMu.Lock()
	effects := w.doorEffects
	w.doorEffects = nil
	w.doorMu.Unlock()
	effects.Run()
}

// beginReload holds every other door change back until endReload.
func (w *WorldObjects) beginReload() {
	w.lockDoors()
	w.reloading = true
	w.doorMu.Unlock()
}

// endReload lets the changes beginReload held back go on.
func (w *WorldObjects) endReload() {
	w.doorMu.Lock()
	w.reloading = false
	w.doorMu.Unlock()
	w.reloaded.Broadcast()
}

// reloadStep decides one step of the reload in progress under doorMu, then
// runs its effects.
func (w *WorldObjects) reloadStep(decide func()) {
	w.doorMu.Lock()
	defer w.unlockDoors()
	decide()
}

// broadcastStatus queues the broadcast of obj's status as it is now; the
// caller holds doorMu.
func (w *WorldObjects) broadcastStatus(obj *door.Object) {
	status := obj.Status()
	w.doorEffects.Add(func() { obj.BroadcastStatus(status) })
}

// blockGeo queues putting obj's blocker into geodata; the caller holds
// doorMu.
func (w *WorldObjects) blockGeo(obj *door.Object) {
	w.doorEffects.Add(func() { w.geo.AddObject(obj) })
}

// unblockGeo queues taking obj's blocker out of geodata; the caller holds
// doorMu.
func (w *WorldObjects) unblockGeo(obj *door.Object) {
	w.doorEffects.Add(func() { w.geo.RemoveObject(obj) })
}
