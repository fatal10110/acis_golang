package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// OpcodeCharSelected is the wire opcode for CharSelected, sent once a
// character slot is chosen and its state has moved to entering. It echoes
// the chosen character and carries the session id the client presents back
// once it sends EnterWorld.
const OpcodeCharSelected = opcode.GameServerCharSelected

// CharSelectedSnapshot is everything CharSelected needs about the character
// entering the world and the session confirming it. Player is read from the
// fully restored character (runtime template, equipment and skills
// attached): the packet carries its computed base attributes.
type CharSelectedSnapshot struct {
	Player playerinfo.Selected

	// SessionID is the session-key half the client must present back
	// unchanged once it sends EnterWorld.
	SessionID int32

	// GameTime is the current in-game minute of day, 0-1439, from the
	// server's game clock.
	GameTime int32
}

// FrameCharSelected builds the CharSelected packet for s as an owned frame.
func FrameCharSelected(s CharSelectedSnapshot) wire.Frame {
	w := newFrameWriter(OpcodeCharSelected)
	writeCharSelected(w, s)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writeCharSelected(w *wire.Writer, s CharSelectedSnapshot) {
	c := s.Player
	w.WriteString(c.Name)
	w.WriteInt32(c.ObjectID)
	w.WriteString(c.Title)
	w.WriteInt32(s.SessionID)
	w.WriteInt32(c.ClanID)
	w.WriteInt32(0) // unknown

	w.WriteInt32(int32(c.Sex))
	w.WriteInt32(int32(c.Race))
	w.WriteInt32(int32(c.ClassID))

	w.WriteInt32(1)

	w.WriteInt32(int32(c.X))
	w.WriteInt32(int32(c.Y))
	w.WriteInt32(int32(c.Z))
	w.WriteFloat64(c.CurrentHP)
	w.WriteFloat64(c.CurrentMP)
	w.WriteInt32(int32(c.SP))
	w.WriteInt64(c.Exp)
	w.WriteInt32(int32(c.Level))
	w.WriteInt32(int32(c.Karma))
	w.WriteInt32(int32(c.PKKills))
	w.WriteInt32(int32(c.INT))
	w.WriteInt32(int32(c.STR))
	w.WriteInt32(int32(c.CON))
	w.WriteInt32(int32(c.MEN))
	w.WriteInt32(int32(c.DEX))
	w.WriteInt32(int32(c.WIT))

	for i := 0; i < 30; i++ {
		w.WriteInt32(0)
	}
	w.WriteInt32(0) // reserved
	w.WriteInt32(0) // reserved

	w.WriteInt32(s.GameTime) // current in-game minute of day

	w.WriteInt32(0) // reserved

	w.WriteInt32(int32(c.ClassID))

	w.WriteInt32(0) // reserved
	w.WriteInt32(0) // reserved
	w.WriteInt32(0) // reserved
	w.WriteInt32(0) // reserved
}
