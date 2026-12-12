package serverpackets

import (
	"bytes"
	"fmt"

	"github.com/fatal10110/acis_golang/shared/crypt"
)

// The login crypt follows a payload with 1 to 8 filler bytes up to a Blowfish
// block boundary. Within them and after them it reserves a 4-byte checksum, and
// in the first packet also the 4-byte key of its XOR pass.
const (
	checksumSize = 4
	xorKeySize   = 4
)

// Unpad cuts a decrypted login frame down to the payload it carries, which is
// what the decoders take. frame is the frame after DecryptFirst or Decrypt; the
// returned payload shares its memory. The payload's length follows from the
// opcode (and, for ServerList, the row count), and the frame must be exactly as
// long as the crypt makes that payload, its filler zero.
func Unpad(frame []byte) ([]byte, error) {
	if len(frame) == 0 {
		return nil, fmt.Errorf("serverpackets: empty frame")
	}
	var n int
	reserved := checksumSize
	switch frame[0] {
	case OpcodeInit:
		n, reserved = initSize, xorKeySize+checksumSize
	case OpcodeGGAuth:
		n = ggAuthSize
	case OpcodeLoginOk:
		n = loginOkSize
	case OpcodeLoginFail:
		n = loginFailSize
	case OpcodeServerList:
		if len(frame) < serverListHeadSize {
			return nil, fmt.Errorf("serverpackets: ServerList frame of %d bytes", len(frame))
		}
		n = serverListHeadSize + int(frame[1])*serverEntrySize
	case OpcodePlayOk:
		n = playOkSize
	case OpcodePlayFail:
		n = playFailSize
	case OpcodeAccountKicked:
		n = accountKickedSize
	default:
		return nil, fmt.Errorf("serverpackets: unknown opcode %#02x", frame[0])
	}
	if want := crypt.PaddedSize(n + reserved); len(frame) != want {
		return nil, fmt.Errorf("serverpackets: opcode %#02x frame of %d bytes, want %d", frame[0], len(frame), want)
	}
	zero := len(bytes.Trim(frame[n:len(frame)-reserved], "\x00")) == 0
	if frame[0] == OpcodeInit {
		// The first packet ends with the XOR key and then a zero word, where
		// every later one ends with its checksum.
		zero = zero && len(bytes.Trim(frame[len(frame)-checksumSize:], "\x00")) == 0
	}
	if !zero {
		return nil, fmt.Errorf("serverpackets: opcode %#02x frame: data after the %d-byte payload", frame[0], n)
	}
	return frame[:n], nil
}
