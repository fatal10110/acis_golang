package npc

import (
	"slices"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/player"
)

// CanTeach reports whether this NPC trains profession classID: its
// template's teach list names the profession, or, for a third-tier
// profession, the second-tier one it upgrades from.
func (f *Folk) CanTeach(classID int) bool {
	teach := f.Instance.Template.TeachTo
	if teach == nil {
		return false
	}
	if level, ok := player.ClassLevel(classID); ok && level == 3 {
		classID, _ = player.ClassParent(classID)
	}
	return slices.Contains(teach, classID)
}
