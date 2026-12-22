package chat

import "github.com/fatal10110/acis_golang/internal/gameserver/social/relation"

// Punished is the punishment state of a player that chats or is whispered to.
type Punished interface {
	ChatBanned() bool
	Jailed() bool
}

// MaySpeak reports whether speaker may say an admitted line; one that may
// not is told so. A chat ban silences anyone, jail everyone but a game
// master. gm is as for Admit.
func MaySpeak(speaker Punished, gm bool) bool {
	return !speaker.ChatBanned() && (gm || !speaker.Jailed())
}

// Recipient is the player in the world a whisper is addressed to.
type Recipient interface {
	Punished
	ObjectID() int32
	BlockingAll() bool
}

// BlockList answers what in owner's block settings refuses sender, as
// relation.Manager.BlockCause does.
type BlockList interface {
	BlockCause(owner, sender int32, blocksEverything bool) relation.BlockCause
}

// TellRefusal is why a whisper is not delivered, in the order the refusals
// are checked.
type TellRefusal int

const (
	TellAllowed TellRefusal = iota
	// TellRecipientPunished: the recipient is jailed or chat banned.
	TellRecipientPunished
	// TellRecipientBlockingAll: the recipient blocks everything.
	TellRecipientBlockingAll
	// TellSpeakerBlocked: the speaker is on the recipient's block list.
	TellSpeakerBlocked
)

// CheckTell returns the first refusal a whisper from speakerID to to meets,
// or TellAllowed. A game master's whisper passes both blocks, but not the
// recipient's punishment. gm is as for Admit.
func CheckTell(speakerID int32, gm bool, to Recipient, blocks BlockList) TellRefusal {
	switch {
	case to.Jailed() || to.ChatBanned():
		return TellRecipientPunished
	case gm:
		return TellAllowed
	}
	switch blocks.BlockCause(to.ObjectID(), speakerID, to.BlockingAll()) {
	case relation.BlocksEverything:
		return TellRecipientBlockingAll
	case relation.BlocksSender:
		return TellSpeakerBlocked
	default:
		return TellAllowed
	}
}
