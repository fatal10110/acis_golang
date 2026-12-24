package clanhall

import (
	"context"
	"slices"

	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/zone"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// This file is where the halls and their sieges meet: the owner the sieges
// change, and the sieges as the rest of the server reaches them.

// ownerOf is h's owner for the hall sieges, the halls' mu held.
type ownerOf struct {
	hs *Halls
	h  *hall
}

func (o ownerOf) OwnerID() int32            { return o.h.ownerID }
func (o ownerOf) Set(cl *clan.Clan)         { o.hs.setOwnerLocked(o.h, cl) }
func (o ownerOf) Free()                     { o.hs.freeLocked(o.h) }
func (o ownerOf) Store()                    { o.hs.updateLocked(o.h) }
func (o ownerOf) Bidding(clanID int32) bool { return o.hs.bidAt[clanID] != 0 }

// withOwner runs f on hall hallID's owner, mu held.
func (hs *Halls) withOwner(hallID int32, f func(hallOwner)) {
	hs.mu.Lock()
	defer hs.mu.Unlock()
	f(ownerOf{hs: hs, h: hs.byID[hallID]})
}

// ForgetClan drops cl, a clan being destroyed, from the halls. Its
// standing bid is withdrawn as a cancelled one is (#5113), so it can
// never win nor be paid out; the refund finds the clan gone and pays
// nothing, its warehouse being destroyed with it. A clan owning no hall
// leaves every siege's attackers; a clan owning a siegable hall loses it,
// its hall id cleared, and ForgetClan reports true: cl, gone from the
// clan table, is the caller's to tell.
func (hs *Halls) ForgetClan(cl *clan.Clan) (freed bool) {
	if hs == nil {
		return false
	}
	// Both sides change as one, the sieges' mu taken first.
	hs.sieges.mu.Lock()
	defer hs.sieges.mu.Unlock()
	hs.mu.Lock()
	defer hs.mu.Unlock()
	hs.withdrawBidLocked(cl)
	delete(hs.bidAt, cl.ID())
	hallID := cl.HallID()
	if hallID == 0 {
		hs.sieges.dropAttackerLocked(cl.ID())
		return false
	}
	h, ok := hs.byID[hallID]
	if !ok || !h.data.IsSiegable() || h.ownerID != cl.ID() {
		return false
	}
	hs.freeLocked(h)
	cl.SetHallID(0)
	return true
}

// Siege returns siegable hall hallID's siege.
func (hs *Halls) Siege(hallID int32) (*HallSiege, bool) {
	if hs == nil {
		return nil, false
	}
	return hs.sieges.get(hallID)
}

// SiegeInProgress reports whether siegable hall hallID's siege is being
// fought.
func (hs *Halls) SiegeInProgress(hallID int32) bool {
	s, ok := hs.Siege(hallID)
	return ok && s.InProgress()
}

// ActiveSiegeAt returns the hall siege whose battlefield is on and holds the
// point (x, y, z). A hall with no script running its siege has none.
func (hs *Halls) ActiveSiegeAt(x, y, z int) (*HallSiege, bool) {
	if hs == nil {
		return nil, false
	}
	return hs.sieges.activeAt(x, y, z)
}

// ClanRestartPointAt returns where a player of clanID standing at (x, y, z)
// restarts to town: the restart point the hall siege whose battlefield is
// on there keeps for the clan. A clanID of 0 has none.
func (hs *Halls) ClanRestartPointAt(x, y, z int, clanID int32) (location.Location, bool) {
	if clanID == 0 {
		return location.Location{}, false
	}
	s, ok := hs.ActiveSiegeAt(x, y, z)
	if !ok {
		return location.Location{}, false
	}
	return s.restartPoint(clanID)
}

// ClanParticipating reports whether clanID attacks a hall's siege.
func (hs *Halls) ClanParticipating(clanID int32) bool {
	return hs != nil && clanID != 0 && hs.sieges.attacking(clanID)
}

// Besieging reports whether clanID attacks a hall siege being fought.
func (hs *Halls) Besieging(clanID int32) bool {
	return hs != nil && clanID != 0 && hs.sieges.besieging(clanID)
}

// SiegableHallOfNPC returns the siegable hall whose NPCs list the template
// npcID.
func (hs *Halls) SiegableHallOfNPC(npcID int) (int32, bool) {
	if hs == nil {
		return 0, false
	}
	for _, st := range hs.sieges.order {
		if slices.Contains(st.data.NPCs, npcID) {
			return st.id(), true
		}
	}
	return 0, false
}

// RestoreSieges loads the stored siege attackers, the Rainbow Springs
// decrees and the flag war registrations from store, which then stores
// their changes. Run it once at boot, after Restore. A hall takes its
// stored attackers as a script binds its siege.
func (hs *Halls) RestoreSieges(ctx context.Context, store SiegeStore) error {
	if hs == nil || store == nil {
		return nil
	}
	return hs.sieges.restore(ctx, store)
}

// BindSiege makes script run siegable hall hallID's siege, reporting false
// for a hall that is not siegable, has no stored row and so no siege date,
// or whose siege a script runs already. The hall takes its stored attackers
// that are still clans, Rainbow Springs and a script loading its own
// attackers none, and its registrations close an hour before its siege
// date: at once when that hour has come. Once the sieges run (RunSieges)
// that step is armed now, before then as they start.
func (hs *Halls) BindSiege(hallID int32, script SiegeScript) (*HallSiege, bool) {
	if hs == nil {
		return nil, false
	}
	return hs.sieges.bind(hallID, script)
}

// RunSieges runs the hall sieges with cfg from now on, telling the world
// through notify, each turning on the siege zone of fields whose residence
// is its hall. Every hall's siege guards its gates; each siege a script
// runs already has its registrations' close armed. Call it once, after
// Start.
func (hs *Halls) RunSieges(cfg SiegeConfig, notify SiegeNotifier, fields []*zone.Siege) {
	if hs == nil {
		return
	}
	hs.sieges.run(cfg, notify, fields)
}

// RebindBattlefields moves each hall siege onto the battlefield of fields
// whose residence is its hall (none when fields has none), as a zone reload
// reads the battlefields anew: the new battlefield is on while the one it
// replaces is. Call it before fields hold anyone.
func (hs *Halls) RebindBattlefields(fields []*zone.Siege) {
	if hs == nil {
		return
	}
	hs.sieges.rebind(fields)
}

// RainbowDecrees returns the decrees each clan handed in for Rainbow
// Springs.
func (hs *Halls) RainbowDecrees() map[int32]int { return hs.sieges.rainbowDecrees() }

// AddRainbowDecrees records and stores the decrees clanID handed in.
func (hs *Halls) AddRainbowDecrees(clanID int32, count int) {
	hs.sieges.addRainbowDecrees(clanID, count)
}

// RemoveRainbowDecrees drops, and stores, the decrees clanID handed in,
// and returns them; false when it handed in none.
func (hs *Halls) RemoveRainbowDecrees(clanID int32) (int, bool) {
	return hs.sieges.removeRainbowDecrees(clanID)
}

// ForgetRainbowDecrees drops the decrees clanID handed in, keeping their
// stored row until the decrees are cleared.
func (hs *Halls) ForgetRainbowDecrees(clanID int32) { hs.sieges.forgetRainbowDecrees(clanID) }

// ClearRainbowDecrees drops, and stores, every clan's decrees.
func (hs *Halls) ClearRainbowDecrees() { hs.sieges.clearRainbowDecrees() }
