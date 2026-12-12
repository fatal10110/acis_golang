package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Olympiad match server packet sub-opcodes.
const (
	OpcodeExOlympiadUserInfo    = opcode.GameServerExOlympiadUserInfo
	OpcodeExOlympiadSpelledInfo = opcode.GameServerExOlympiadSpelledInfo
	OpcodeExOlympiadMode        = opcode.GameServerExOlympiadMode
	OpcodeExOlympiadMatchEnd    = opcode.GameServerExOlympiadMatchEnd
)

// Olympiad modes ExOlympiadMode switches the receiver's client to.
const (
	OlympiadModeNone  = wireconst.OlympiadModeNone
	OlympiadModeSide1 = wireconst.OlympiadModeSide1
	OlympiadModeSide2 = wireconst.OlympiadModeSide2
	// OlympiadModeObserver is a stadium's spectator.
	OlympiadModeObserver = wireconst.OlympiadModeObserver
)

// Olympiad match system message ids.
const (
	SystemMessageEnterOlympiadStadiumInS1Seconds = wireconst.SystemMessageEnterOlympiadStadiumInS1Seconds // number: seconds
	SystemMessageOlympiadOpponentEndedTheGame    = wireconst.SystemMessageOlympiadOpponentEndedTheGame    // no parameter
	SystemMessageOlympiadOpponentUnfit           = wireconst.SystemMessageOlympiadOpponentUnfit           // no parameter
	SystemMessageOlympiadGameStartsInS1Seconds   = wireconst.SystemMessageOlympiadGameStartsInS1Seconds   // number: seconds
	SystemMessageOlympiadStartsTheGame           = wireconst.SystemMessageOlympiadStartsTheGame           // no parameter
	SystemMessageS1HasWonTheGame                 = wireconst.SystemMessageS1HasWonTheGame                 // text: the winner
	SystemMessageOlympiadGameEndedInATie         = wireconst.SystemMessageOlympiadGameEndedInATie         // no parameter
	SystemMessageMovedToTownInS1Seconds          = wireconst.SystemMessageMovedToTownInS1Seconds          // number: seconds
	SystemMessageS1HasGainedS2OlympiadPoints     = wireconst.SystemMessageS1HasGainedS2OlympiadPoints     // text then number
	SystemMessageS1HasLostS2OlympiadPoints       = wireconst.SystemMessageS1HasLostS2OlympiadPoints       // text then number
	SystemMessageSubJobCannotJoinOlympiad        = wireconst.SystemMessageSubJobCannotJoinOlympiad        // no parameter
	SystemMessageWaitingListCannotWatchGame      = wireconst.SystemMessageWaitingListCannotWatchGame      // no parameter
	SystemMessageCannotJoinOlympiadWhileDead     = wireconst.SystemMessageCannotJoinOlympiadWhileDead     // no parameter
	SystemMessageEnteredCombatZone               = wireconst.SystemMessageEnteredCombatZone               // no parameter
	SystemMessageLeftCombatZone                  = wireconst.SystemMessageLeftCombatZone                  // no parameter
)

// FrameExOlympiadMode switches the receiver's client into an Olympiad mode:
// a competitor's side, or none.
func FrameExOlympiadMode(mode int) wire.Frame {
	w := newWriter()
	layout.EncodeExOlympiadMode(w, layout.ExOlympiadMode{Mode: uint8(mode)})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExOlympiadMatchEnd closes the receiver's Olympiad match window.
func FrameExOlympiadMatchEnd() wire.Frame {
	w := newWriter()
	layout.EncodeExOlympiadMatchEnd(w)
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// OlympiadUserInfo is a competitor as an Olympiad match window shows it. The
// gauges are the live values; the packet narrows each to its wire int.
type OlympiadUserInfo struct {
	Side      int
	ObjectID  int32
	Name      string
	ClassID   int32
	HP, MaxHP float64
	CP, MaxCP float64
}

// FrameExOlympiadUserInfo shows one competitor's gauges in the receiver's
// Olympiad match window.
func FrameExOlympiadUserInfo(u OlympiadUserInfo) wire.Frame {
	w := newWriter()
	layout.EncodeExOlympiadUserInfo(w, layout.ExOlympiadUserInfo{
		Side: uint8(u.Side), ObjectID: u.ObjectID, Name: u.Name, ClassID: u.ClassID,
		HP: statInt32(u.HP), MaxHP: statInt32(u.MaxHP), CP: statInt32(u.CP), MaxCP: statInt32(u.MaxCP),
	})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExOlympiadSpelledInfo shows a stadium's spectators the icon list of
// competitor objectID's effects. Every entry reports its whole seconds
// left; a permanent one's -1 ms reads as 0, and toggles get no special
// encoding.
func FrameExOlympiadSpelledInfo(objectID int32, effects []AbnormalStatusEffect) wire.Frame {
	w := newWriter()
	layout.EncodeExOlympiadSpelledInfoHead(w, objectID, len(effects))
	for _, e := range effects {
		layout.EncodeEffectIcon(w, layout.EffectIcon{SkillID: e.SkillID, Level: uint16(e.Level), Seconds: int32(e.DurationMillis / 1000)})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
