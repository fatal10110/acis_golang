package clientpackets

import "github.com/fatal10110/acis_golang/shared/opcode"

// OpcodeRequestNewCharacter is the wire opcode for RequestNewCharacter,
// valid once a client is authenticated. It carries no payload beyond the
// opcode: it simply asks for the list of professions the creation screen
// should offer.
const OpcodeRequestNewCharacter = opcode.GameClientRequestNewCharacter
