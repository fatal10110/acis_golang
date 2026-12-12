// Package serverpackets holds the layout of the packets a login server sends:
// for each, the struct of its wire fields, the Encode function the server runs
// and the Decode function a client runs.
//
// An encoder appends the whole payload, opcode included, to the writer it is
// given and does not validate. A decoder takes the whole payload and accepts
// only what its encoder writes: a short payload, bytes after the packet,
// another opcode, a fixed field holding another value or a flag that is neither
// 0 nor 1 is an error. The login crypt pads and checksums what it encrypts, so
// a client cuts a decrypted frame down to the payload with Unpad first. Unpad
// holds a frame to the exact padded length; the content of the filler is
// unspecified.
package serverpackets
