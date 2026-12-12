package serverpackets

import (
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Friend and block list packet opcodes.
const (
	OpcodeFriendAddRequestResult = opcode.GameServerFriendAddRequestResult
	OpcodeL2FriendStatus         = opcode.GameServerL2FriendStatus
	OpcodeFriendAddRequest       = opcode.GameServerFriendAddRequest
	OpcodeL2Friend               = opcode.GameServerL2Friend
	OpcodeL2FriendSay            = opcode.GameServerL2FriendSay
)

// L2Friend actions: the row is added to or removed from the client's friend
// list.
const (
	L2FriendAdd    = wireconst.L2FriendAdd
	L2FriendRemove = wireconst.L2FriendRemove
)

// FrameFriendAddRequestResult builds the invitation outcome sent to each
// side: accepted, or failed/refused.
func FrameFriendAddRequestResult(accepted bool) wire.Frame {
	w := newWriter()
	layout.EncodeFriendAddRequestResult(w, layout.FriendAddRequestResult{Accepted: accepted})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameFriendAddRequest builds the invitation dialog shown to the invited
// player, naming who invites it.
func FrameFriendAddRequest(requesterName string) wire.Frame {
	w := newWriter()
	layout.EncodeFriendAddRequest(w, layout.FriendAddRequest{Requester: requesterName})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameL2Friend builds one friend list row change. A row for a character
// not in the world carries object id 0 when its id is not known.
func FrameL2Friend(action int32, name string, online bool, objectID int32) wire.Frame {
	w := newWriter()
	layout.EncodeL2Friend(w, layout.L2Friend{Action: action, Name: name, Online: online, ObjectID: objectID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameL2FriendStatus builds the notice that a friend entered or left the
// world.
func FrameL2FriendStatus(online bool, name string, objectID int32) wire.Frame {
	w := newWriter()
	layout.EncodeL2FriendStatus(w, layout.L2FriendStatus{Online: online, Name: name, ObjectID: objectID})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameL2FriendSay builds a friend's private message. failureMessage is 0
// for a delivered message, or the system message id explaining why the
// message was not delivered.
func FrameL2FriendSay(failureMessage int32, receiver, sender, message string) wire.Frame {
	w := newWriter()
	layout.EncodeL2FriendSay(w, layout.L2FriendSay{FailureMessage: failureMessage, Receiver: receiver, Sender: sender, Message: message})
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}
