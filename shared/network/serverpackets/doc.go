// Package serverpackets holds the layout of the packets a game server sends:
// for each, the struct of its wire fields, the Encode function the server runs
// and the Decode function a client runs. A packet that carries nothing the
// sender chooses has the two functions and no struct. A packet whose sender
// picks or converts rows from a list of its own, such as a roster, also has an
// encoder of its head and one of a row, so it writes them without building
// another list. The row encoders of the item, store and workshop lists take a
// pointer, so a long list is not copied row by row.
//
// An encoder appends the whole payload, opcode included, to the writer it is
// given and does not validate; the caller owns the writer. A decoder takes the
// whole payload and accepts only what its encoder writes: a short payload,
// bytes after the packet, another opcode, a fixed field holding another value
// or a flag that is neither 0 nor 1 is an error.
package serverpackets
