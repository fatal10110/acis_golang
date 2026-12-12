// Package clientpackets holds the layout of the packets a game client sends
// the login server: for each, the struct of its fields, the Decode function the
// server runs and the Encode function a client runs.
//
// An encoder appends the whole payload, opcode included, to the writer it is
// given and checks nothing. A decoder takes the decrypted payload as the server
// reads it: a short body is an error, and bytes after the packet (the login
// crypt's padding and checksum) are ignored. It does not read the opcode byte,
// which the server has already dispatched on.
package clientpackets
