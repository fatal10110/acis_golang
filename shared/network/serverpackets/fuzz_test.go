package serverpackets

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/fatal10110/acis_golang/shared/decodefuzz"
)

// FuzzGameServerPackets feeds every server packet decoder the same arbitrary
// payload, starting from what the encoders write. Each must return rather than
// panic, none may allocate more than the payload's length justifies, and what
// one accepts must encode back to the same bytes.
func FuzzGameServerPackets(f *testing.F) {
	for _, rt := range roundTrips {
		f.Add(rt.payload)
		f.Add(rt.payload[:len(rt.payload)-1])
	}
	f.Add([]byte{})
	byPacket := decoders()
	f.Fuzz(func(t *testing.T, payload []byte) {
		for packet, rt := range byPacket {
			decodefuzz.Bounded(t, packet, payload, func() { _, _ = rt.decode(payload) })
			got, err := rt.decode(payload)
			if err != nil {
				continue
			}
			// Text that is not valid UTF-16 decodes to U+FFFD, which cannot
			// encode back to the bytes read.
			if strings.ContainsRune(fmt.Sprint(got), utf8.RuneError) {
				continue
			}
			if again, err := rt.reencode(payload); err != nil || !bytes.Equal(again, payload) {
				t.Errorf("%s: % x re-encodes to % x, %v", packet, payload, again, err)
			}
		}
	})
}
