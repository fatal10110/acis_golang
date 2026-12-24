package network

import (
	"context"

	"github.com/fatal10110/acis_golang/internal/gameserver/access"
	"github.com/fatal10110/acis_golang/internal/gameserver/punish"
	"github.com/fatal10110/acis_golang/internal/gameserver/rename"
)

// newCharacterEditServices gives l the services behind the admin commands that
// change a character's access level, name or punishment. A collaborator cfg
// leaves nil stays a nil interface.
func (l *GameClientLink) newCharacterEditServices(cfg GameClientLinkConfig) {
	rows := characterRows{l}
	l.access = &access.Service{Table: l.admin, GMs: &l.gms, Store: cfg.AccessLevels, Rows: rows, Log: l.log}
	l.punishments = &punish.Service{Store: cfg.Punishments, Rows: rows}
	if l.olympiad != nil {
		l.punishments.Olympiad = l.olympiad
	}
	l.renames = &rename.Service{NPCs: l.npcs, World: l.world, Clans: l.clanService(), Log: l.log}
	if cfg.CharacterEdits != nil {
		l.renames.Store = cfg.CharacterEdits
	}
	if l.roster != nil {
		l.renames.Names = l.roster
	}
}

// characterRows queues the edits of characters' stored rows on their
// persistence lanes.
type characterRows struct{ l *GameClientLink }

// Edit is holdCharacterWrite.
func (r characterRows) Edit(objectID int32, what string, write func(context.Context) error) {
	r.l.holdCharacterWrite(objectID, what, write)
}

// Behind runs job on objectID's lane, behind the jobs already on it.
func (r characterRows) Behind(objectID int32, job func()) {
	r.l.persist.Enqueue(objectID, job)
}
