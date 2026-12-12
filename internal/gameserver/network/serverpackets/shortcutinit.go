package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeShortCutRegister is the wire opcode for ShortCutRegister.
	OpcodeShortCutRegister = opcode.GameServerShortCutRegister
	// OpcodeShortCutInit is the wire opcode for ShortCutInit.
	OpcodeShortCutInit = opcode.GameServerShortCutInit
	// OpcodeShortCutDelete is the wire opcode for ShortCutDelete.
	OpcodeShortCutDelete = opcode.GameServerShortCutDelete
)

// ShortcutType is the client shortcut category ordinal.
type ShortcutType = wireconst.ShortcutType

const (
	ShortcutNone   = wireconst.ShortcutNone
	ShortcutItem   = wireconst.ShortcutItem
	ShortcutSkill  = wireconst.ShortcutSkill
	ShortcutAction = wireconst.ShortcutAction
	ShortcutMacro  = wireconst.ShortcutMacro
	ShortcutRecipe = wireconst.ShortcutRecipe
)

// Shortcut is one client shortcut bar entry.
type Shortcut struct {
	Slot             int32
	Page             int32
	ID               int32
	Type             ShortcutType
	CharacterType    int32
	Level            int32
	SharedReuseGroup int32
	ReuseSeconds     int32
	RemainingSeconds int32
	AugmentationID   int32
}

// FrameShortCutInit builds the shortcut initialization packet.
func FrameShortCutInit(shortcuts []Shortcut) wire.Frame {
	w := newWriter()
	layout.EncodeShortCutInitHead(w, len(shortcuts))
	for _, shortcut := range shortcuts {
		layout.EncodeShortcut(w, wireShortcut(shortcut))
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameShortCutRegister builds the single-shortcut registration packet.
func FrameShortCutRegister(shortcut Shortcut) wire.Frame {
	w := newWriter()
	layout.EncodeShortCutRegister(w, layout.ShortCutRegister{Shortcut: wireShortcut(shortcut)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameShortCutDelete builds the shortcut deletion packet.
func FrameShortCutDelete(slot, page int32) wire.Frame {
	w := newWriter()
	layout.EncodeShortCutDelete(w, layout.ShortCutDelete{Index: slot + page*12})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func wireShortcut(s Shortcut) layout.Shortcut {
	return layout.Shortcut{
		Type:             s.Type,
		Index:            s.Slot + s.Page*12,
		ID:               s.ID,
		CharacterType:    s.CharacterType,
		Level:            s.Level,
		SharedReuseGroup: s.SharedReuseGroup,
		RemainingSeconds: s.RemainingSeconds,
		ReuseSeconds:     s.ReuseSeconds,
		AugmentationID:   s.AugmentationID,
	}
}
