package scenario

import (
	"encoding/binary"

	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
)

// walks are the NPCs whose walks the client was told of (MoveToLocation,
// MoveToPawn) and a walk step may still be after: a walk is forgotten once a
// walk step or a jump takes its NPC, or an advance step lets time run past it.
type walks map[int32]bool

// note records the walks a step of verb sent. A walk step's own are not a new
// walk, and it keeps the other NPCs' for the walk steps after it.
func (w walks) note(verb string, frames [][]byte) {
	switch verb {
	case "walk":
		return
	case "advance":
		clear(w)
	}
	for _, f := range frames {
		if len(f) >= 5 && (f[0] == serverpackets.OpcodeMoveToLocation || f[0] == serverpackets.OpcodeMoveToPawn) {
			w[int32(binary.LittleEndian.Uint32(f[1:5]))] = true
		}
	}
}

// spend reports whether obj's walk started, and forgets it.
func (w walks) spend(obj int32) bool {
	started := w[obj]
	delete(w, obj)
	return started
}
