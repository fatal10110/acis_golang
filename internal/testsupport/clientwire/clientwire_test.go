package clientwire_test

import (
	"bytes"
	"testing"

	"github.com/fatal10110/acis_golang/internal/testsupport/clientwire"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// The behavior suites send these frames to the server's decoders, so their
// layout is pinned here byte by byte rather than derived from the decoders.
func TestPayloadBytes(t *testing.T) {
	target := location.Location{X: 1, Y: 2, Z: -3}
	origin := location.Location{X: 4, Y: 5, Z: 6}
	for _, tt := range []struct {
		name string
		got  []byte
		want []byte
	}{
		{"Action", clientwire.Action(7, 1, 2, -3, false), []byte{
			0x04, 7, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 0xfd, 0xff, 0xff, 0xff, 0,
		}},
		{"shift Action", clientwire.Action(7, 1, 2, 3, true), []byte{
			0x04, 7, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0, 1,
		}},
		{"UseItem", clientwire.UseItem(7, false), []byte{0x14, 7, 0, 0, 0, 0, 0, 0, 0}},
		{"ctrl UseItem", clientwire.UseItem(7, true), []byte{0x14, 7, 0, 0, 0, 1, 0, 0, 0}},
		{"Bypass", clientwire.Bypass("ab"), []byte{0x21, 'a', 0, 'b', 0, 0, 0}},
		{"MoveBackwardToLocation", clientwire.MoveBackwardToLocation(target, origin, 1), []byte{
			0x01, 1, 0, 0, 0, 2, 0, 0, 0, 0xfd, 0xff, 0xff, 0xff, 4, 0, 0, 0, 5, 0, 0, 0, 6, 0, 0, 0, 1, 0, 0, 0,
		}},
		{"JoinParty", clientwire.JoinParty("ab", 2), []byte{0x29, 'a', 0, 'b', 0, 0, 0, 2, 0, 0, 0}},
	} {
		if !bytes.Equal(tt.got, tt.want) {
			t.Errorf("%s = % x, want % x", tt.name, tt.got, tt.want)
		}
	}
}
