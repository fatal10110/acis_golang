package clientpackets

import "github.com/fatal10110/acis_golang/shared/opcode"

// OpcodeLogout is the wire opcode sent when the client asks to leave the
// game world and close the game connection.
const OpcodeLogout = opcode.GameClientLogout
