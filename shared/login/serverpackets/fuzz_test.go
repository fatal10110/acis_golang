package serverpackets

import (
	"bytes"
	"testing"

	"github.com/fatal10110/acis_golang/shared/decodefuzz"
)

// FuzzLoginServerPackets feeds Unpad and every login server packet decoder the
// same arbitrary payload, starting from what the encoders write. Each must
// return rather than panic, none may allocate more than the payload's length
// justifies, and what a decoder accepts must encode back to the same bytes.
func FuzzLoginServerPackets(f *testing.F) {
	for _, rt := range roundTrips {
		f.Add(rt.payload)
		f.Add(rt.payload[:len(rt.payload)-1])
	}
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, payload []byte) {
		decodefuzz.Bounded(t, "Unpad", payload, func() { _, _ = Unpad(payload) })
		for _, rt := range roundTrips {
			decodefuzz.Bounded(t, rt.name, payload, func() { _, _ = rt.decode(payload) })
			if _, err := rt.decode(payload); err != nil {
				continue
			}
			if again, err := rt.reencode(payload); err != nil || !bytes.Equal(again, payload) {
				t.Errorf("%s: % x re-encodes to % x, %v", rt.name, payload, again, err)
			}
		}
	})
}
