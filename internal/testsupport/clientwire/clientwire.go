// Package clientwire encodes the client packets that several behavior suites
// send, so the suites share one copy of each.
package clientwire

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/clientpackets"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// RequestGameStart is the RequestGameStart packet selecting character slot.
func RequestGameStart(slot int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestGameStart)
	w.WriteInt32(slot)
	w.WriteUint16(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	w.WriteInt32(0)
	return w.Bytes()
}

// EnterWorld is the EnterWorld packet.
func EnterWorld() []byte {
	return wire.NewPacketWriter(clientpackets.OpcodeEnterWorld).Bytes()
}

// SingleOpcode is a packet that is only its opcode.
func SingleOpcode(opcode byte) []byte {
	return wire.NewPacketWriter(opcode).Bytes()
}

// Action is the Action packet clicking objectID from origin x, y, z; shift
// marks a shift-click.
func Action(objectID, x, y, z int32, shift bool) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeAction)
	w.WriteInt32(objectID)
	w.WriteInt32(x)
	w.WriteInt32(y)
	w.WriteInt32(z)
	w.WriteUint8(wire.BoolByte(shift))
	return w.Bytes()
}

// UseItem is the UseItem packet for the item objectID; ctrl marks a
// ctrl-click.
func UseItem(objectID int32, ctrl bool) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeUseItem)
	w.WriteInt32(objectID)
	w.WriteInt32(wire.BoolInt32(ctrl))
	return w.Bytes()
}

// Bypass is the RequestBypassToServer packet carrying command.
func Bypass(command string) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestBypassToServer)
	w.WriteString(command)
	return w.Bytes()
}

// MoveBackwardToLocation is the MoveBackwardToLocation packet asking to walk
// from origin to target with the given movement mode.
func MoveBackwardToLocation(target, origin location.Location, moveMovement int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeMoveBackwardToLocation)
	for _, v := range []int{target.X, target.Y, target.Z, origin.X, origin.Y, origin.Z} {
		w.WriteInt32(int32(v))
	}
	w.WriteInt32(moveMovement)
	return w.Bytes()
}

// JoinParty is the RequestJoinParty packet inviting name under loot rule
// loot.
func JoinParty(name string, loot int32) []byte {
	w := wire.NewPacketWriter(clientpackets.OpcodeRequestJoinParty)
	w.WriteString(name)
	w.WriteInt32(loot)
	return w.Bytes()
}
