package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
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
	c := s.Player
	w := newWriter()
	layout.EncodeCharSelected(w, layout.CharSelected{
		Name:      c.Name,
		ObjectID:  c.ObjectID,
		Title:     c.Title,
		SessionID: s.SessionID,
		ClanID:    c.ClanID,
		Sex:       int32(c.Sex),
		Race:      int32(c.Race),
		ClassID:   int32(c.ClassID),
		At:        location.Location{X: c.X, Y: c.Y, Z: c.Z},
		CurHP:     c.CurrentHP,
		CurMP:     c.CurrentMP,
		SP:        int32(c.SP),
		Exp:       c.Exp,
		Level:     int32(c.Level),
		Karma:     int32(c.Karma),
		PKKills:   int32(c.PKKills),
		INT:       int32(c.INT),
		STR:       int32(c.STR),
		CON:       int32(c.CON),
		MEN:       int32(c.MEN),
		DEX:       int32(c.DEX),
		WIT:       int32(c.WIT),
		GameTime:  s.GameTime,
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
