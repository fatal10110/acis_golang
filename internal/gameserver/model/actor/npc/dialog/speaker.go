// Package dialog is what a civilian NPC says: the pages of its chat window
// and what each command of its dialog links asks for. It recognises the
// commands and leaves what they do to the caller.
package dialog

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"

// Roles is what a dialog reads of the live NPC beyond its Instance.
type Roles interface {
	// VillageMaster reports whether the NPC is a village master.
	VillageMaster() bool
	// MassTeleportPending reports whether a mass gatekeeper's teleport is
	// armed.
	MassTeleportPending() bool
}

// Speaker is the civilian NPC a dialog speaks for.
type Speaker struct {
	inst  *npc.Instance
	roles Roles
}

// Of returns the Speaker of inst, whose live NPC is roles.
func Of(inst *npc.Instance, roles Roles) Speaker { return Speaker{inst: inst, roles: roles} }

func (s Speaker) kind() npc.InstanceKind { return s.inst.Kind }

// npcID is the template id the NPC's pages are named after.
func (s Speaker) npcID() int { return s.inst.Template.ID }

func (s Speaker) objectID() int32 { return s.inst.ObjectID }
