package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// FriendAddRequestResult tells each side of a friend invitation its outcome.
type FriendAddRequestResult struct {
	Accepted bool
}

// EncodeFriendAddRequestResult writes a FriendAddRequestResult payload.
func EncodeFriendAddRequestResult(w *wire.Writer, p FriendAddRequestResult) {
	w.WriteUint8(opcode.GameServerFriendAddRequestResult)
	w.WriteInt32(wire.BoolInt32(p.Accepted))
}

// DecodeFriendAddRequestResult parses a FriendAddRequestResult payload.
func DecodeFriendAddRequestResult(payload []byte) (FriendAddRequestResult, error) {
	r := newReader("FriendAddRequestResult", opcode.GameServerFriendAddRequestResult, payload)
	return decoded(&r, FriendAddRequestResult{Accepted: r.flag()})
}

// FriendAddRequest asks the receiver to add Requester as a friend.
type FriendAddRequest struct {
	Requester string
}

// EncodeFriendAddRequest writes a FriendAddRequest payload.
func EncodeFriendAddRequest(w *wire.Writer, p FriendAddRequest) {
	w.WriteUint8(opcode.GameServerFriendAddRequest)
	w.WriteString(p.Requester)
}

// DecodeFriendAddRequest parses a FriendAddRequest payload.
func DecodeFriendAddRequest(payload []byte) (FriendAddRequest, error) {
	r := newReader("FriendAddRequest", opcode.GameServerFriendAddRequest, payload)
	return decoded(&r, FriendAddRequest{Requester: r.ReadString()})
}

// L2Friend is one friend list row change.
type L2Friend struct {
	// Action adds or removes the row.
	Action int32
	Name   string
	Online bool
	// ObjectID is 0 for a character not in the world whose id is not known.
	ObjectID int32
}

// EncodeL2Friend writes a L2Friend payload.
func EncodeL2Friend(w *wire.Writer, p L2Friend) {
	w.WriteUint8(opcode.GameServerL2Friend)
	w.WriteInt32(p.Action)
	w.WriteInt32(0)
	w.WriteString(p.Name)
	w.WriteInt32(wire.BoolInt32(p.Online))
	w.WriteInt32(p.ObjectID)
}

// DecodeL2Friend parses a L2Friend payload.
func DecodeL2Friend(payload []byte) (L2Friend, error) {
	r := newReader("L2Friend", opcode.GameServerL2Friend, payload)
	p := L2Friend{Action: r.ReadInt32()}
	r.fixed(0)
	p.Name, p.Online, p.ObjectID = r.ReadString(), r.flag(), r.ReadInt32()
	return decoded(&r, p)
}

// L2FriendStatus tells that a friend entered or left the world.
type L2FriendStatus struct {
	Online   bool
	Name     string
	ObjectID int32
}

// EncodeL2FriendStatus writes a L2FriendStatus payload.
func EncodeL2FriendStatus(w *wire.Writer, p L2FriendStatus) {
	w.WriteUint8(opcode.GameServerL2FriendStatus)
	w.WriteInt32(wire.BoolInt32(p.Online))
	w.WriteString(p.Name)
	w.WriteInt32(p.ObjectID)
}

// DecodeL2FriendStatus parses a L2FriendStatus payload.
func DecodeL2FriendStatus(payload []byte) (L2FriendStatus, error) {
	r := newReader("L2FriendStatus", opcode.GameServerL2FriendStatus, payload)
	return decoded(&r, L2FriendStatus{Online: r.flag(), Name: r.ReadString(), ObjectID: r.ReadInt32()})
}

// L2FriendSay is a friend's private message.
type L2FriendSay struct {
	// FailureMessage is 0 for a delivered message, or the system message id
	// explaining why the message was not delivered.
	FailureMessage int32
	Receiver       string
	Sender         string
	Message        string
}

// EncodeL2FriendSay writes a L2FriendSay payload.
func EncodeL2FriendSay(w *wire.Writer, p L2FriendSay) {
	w.WriteUint8(opcode.GameServerL2FriendSay)
	w.WriteInt32(p.FailureMessage)
	w.WriteString(p.Receiver)
	w.WriteString(p.Sender)
	w.WriteString(p.Message)
}

// DecodeL2FriendSay parses a L2FriendSay payload.
func DecodeL2FriendSay(payload []byte) (L2FriendSay, error) {
	r := newReader("L2FriendSay", opcode.GameServerL2FriendSay, payload)
	return decoded(&r, L2FriendSay{FailureMessage: r.ReadInt32(), Receiver: r.ReadString(), Sender: r.ReadString(), Message: r.ReadString()})
}

// FriendListEntry is one friend list row. The wire repeats ObjectID for an
// online friend and carries 0 there for an offline one.
type FriendListEntry struct {
	ObjectID int32
	Name     string
	Online   bool
}

// friendListEntryMinSize is the wire size of a row with an empty name.
const friendListEntryMinSize = 14

// FriendList is the friend list.
type FriendList struct {
	Friends []FriendListEntry
}

// EncodeFriendList writes a FriendList payload.
func EncodeFriendList(w *wire.Writer, p FriendList) {
	w.WriteUint8(opcode.GameServerFriendList)
	w.WriteInt32(int32(len(p.Friends)))
	for _, f := range p.Friends {
		w.WriteInt32(f.ObjectID)
		w.WriteString(f.Name)
		w.WriteInt32(wire.BoolInt32(f.Online))
		w.WriteInt32(f.onlineObjectID())
	}
}

func (f FriendListEntry) onlineObjectID() int32 {
	if f.Online {
		return f.ObjectID
	}
	return 0
}

// DecodeFriendList parses a FriendList payload.
func DecodeFriendList(payload []byte) (FriendList, error) {
	r := newReader("FriendList", opcode.GameServerFriendList, payload)
	p := FriendList{Friends: rows(&r, friendListEntryMinSize, func() FriendListEntry {
		f := FriendListEntry{ObjectID: r.ReadInt32(), Name: r.ReadString(), Online: r.flag()}
		r.fixed(f.onlineObjectID())
		return f
	})}
	return decoded(&r, p)
}
