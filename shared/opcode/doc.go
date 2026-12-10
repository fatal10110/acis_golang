// Package opcode holds the opcodes of the client protocol: the byte, or the
// Extended sub-opcode, that names each packet of the game and login
// connections. Each value is declared here and nowhere else.
//
// A constant's prefix names who sends the packet: GameServer and GameClient
// on a game connection, LoginServer and LoginClient on a login connection.
// The same suffix under two prefixes is two different packets.
//
// A uint16 constant is an Extended sub-opcode, sent little-endian after the
// connection's Extended opcode. Every other constant is the first byte.
package opcode
