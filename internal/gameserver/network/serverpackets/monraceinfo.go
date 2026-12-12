package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeMonRaceInfo is the wire opcode for MonRaceInfo, the monster race
// track's race state.
const OpcodeMonRaceInfo = opcode.GameServerMonRaceInfo

// The layout holds as many lanes as a race has runners.
var _ [event.DerbyLanes]struct{} = [layout.MonRaceLanes]struct{}{}

// FrameMonRaceInfo builds the MonRaceInfo packet of race: its phase codes,
// then each lane's runner, path, body and segment speeds. The speeds are
// written only for a race whose first code is 0, zeros otherwise.
func FrameMonRaceInfo(race event.DerbyRace) wire.Frame {
	p := layout.MonRaceInfo{Code1: race.Code1, Code2: race.Code2}
	for i, r := range race.Runners {
		p.Runners[i] = layout.MonRaceRunner{
			ObjectID:        r.ObjectID,
			NPCID:           int32(r.NpcID + 1000000),
			CollisionHeight: r.CollisionHeight,
			CollisionRadius: r.CollisionRadius,
			Speeds:          race.Speeds[i],
		}
	}
	w := newWriter()
	layout.EncodeMonRaceInfo(w, p)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
