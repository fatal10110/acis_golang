package combat

import (
	"encoding/binary"
	"fmt"
	"slices"
	"testing"

	"github.com/fatal10110/acis_golang/internal/gameserver/model/residence"
	"github.com/fatal10110/acis_golang/internal/gameserver/network/serverpackets"
	"github.com/fatal10110/acis_golang/internal/gameservertest"
	"github.com/fatal10110/acis_golang/shared/model/location"
)

// restartFrames is every frame sent for a restart, in order, as opcodes, a
// SystemMessage with its id and an extended packet with its sub-opcode.
func restartFrames(frames [][]byte) []string {
	log := make([]string, 0, len(frames))
	for _, f := range frames {
		name := fmt.Sprintf("%#x", f[0])
		switch f[0] {
		case serverpackets.OpcodeExtended:
			name += fmt.Sprintf(":%#x", binary.LittleEndian.Uint16(f[1:]))
		case serverpackets.OpcodeSystemMessage:
			name += fmt.Sprintf(":%d", wireReader(f[1:]).ReadInt32())
		}
		log = append(log, name)
	}
	return log
}

// TestRestartFrameSequence pins every frame each restart choice is answered
// with, and the point it lands near: the town, a clan hall, a castle, a siege
// headquarters, the besieged castle's own spawn while Dawn holds the Seal of
// Strife, and a choice the player may not use, answered with nothing.
func TestRestartFrameSequence(t *testing.T) {
	t.Parallel()
	inSiege := func(r siegeRestarter) func(*testing.T) (*gameservertest.Server, int32) {
		return func(t *testing.T) (*gameservertest.Server, int32) {
			srv, objID, _ := bootSiegeRestart(t, r)
			return srv, objID
		}
	}
	outside := func(clan *restartClan) func(*testing.T) (*gameservertest.Server, int32) {
		return func(t *testing.T) (*gameservertest.Server, int32) {
			srv, objID, _ := bootDeadAtRestart(t, clan, userAccess)
			return srv, objID
		}
	}
	// StatusUpdate, Revive, EtcStatusUpdate, the ActionFailed of each action the
	// jump aborts, then TeleportToLocation; a jump off a battlefield adds what
	// leaving it sends.
	revived := []string{"0xe", "0x7", "0xf3", "0x25", "0x25", "0x25", "0x25", "0x25", "0x28"}
	town := func(*testing.T) []location.Location { return []location.Location{townRestartPoint} }
	for _, tt := range []struct {
		name    string
		boot    func(*testing.T) (*gameservertest.Server, int32)
		request int32
		waits   bool // the siege attacker respawn delay
		want    []string
		dest    func(*testing.T) []location.Location // nil for a refusal
	}{
		{name: "town", boot: outside(nil), want: revived, dest: town},
		{name: "clan hall", boot: outside(&restartClan{hall: restartHallID}), request: 1, want: revived, dest: func(t *testing.T) []location.Location { return ownerSpawns(t, "hall") }},
		{name: "castle", boot: outside(&restartClan{castle: restartCastleID}), request: 2, want: revived, dest: func(t *testing.T) []location.Location { return ownerSpawns(t, "castle") }},
		{name: "besieged castle defended", boot: inSiege(siegeRestarter{side: "DEFENDER"}), request: 2, want: append(slices.Clone(revived), "0x64:284", "0x4", "0xfe:0x32"), dest: func(t *testing.T) []location.Location { return ownerSpawns(t, "castle") }},
		{name: "castle attacked", boot: inSiege(siegeRestarter{side: "ATTACKER"}), request: 2, waits: true, want: append(slices.Clone(revived), "0x64:284", "0xfe:0x32"), dest: town},
		{name: "siege headquarters", boot: inSiege(siegeRestarter{side: "ATTACKER", hq: true}), request: 3, waits: true, want: append(slices.Clone(revived), "0x64:284", "0x12", "0xfe:0x32"), dest: func(*testing.T) []location.Location { return []location.Location{siegeHQPoint} }},
		{name: "Seal of Strife", boot: inSiege(siegeRestarter{side: "DEFENDER", dawnStrife: true}), want: append(slices.Clone(revived), "0x64:284", "0x4", "0xfe:0x32"), dest: func(t *testing.T) []location.Location { return castleSpawns(t, residence.SpawnOther) }},
		{name: "castle not owned", boot: outside(&restartClan{}), request: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv, objID := tt.boot(t)
			c := srv.Client
			c.Send(encodeRequestRestartPoint(tt.request))
			if tt.waits {
				if early := srv.ReadQueued(t, c); len(early) != 0 {
					t.Fatalf("frames before the respawn delay = %v, want none", restartFrames(early))
				}
				srv.Advance(t, siegeRespawn)
			}
			frames := srv.ReadQueued(t, c)
			if got := restartFrames(frames); !slices.Equal(got, tt.want) {
				t.Errorf("restart sent %q, want %q", got, tt.want)
			}
			if tt.dest == nil {
				return
			}
			jump := indexOf(frames, 0, serverpackets.OpcodeTeleportToLocation, objID)
			if jump < 0 {
				t.Fatal("restart sent no TeleportToLocation")
			}
			r := wireReader(frames[jump][5:])
			at := location.Location{X: int(r.ReadInt32()), Y: int(r.ReadInt32()), Z: int(r.ReadInt32())}
			if want := tt.dest(t); !nearAny(at, want) {
				t.Fatalf("restart destination = %+v, want within scatter of one of %+v", at, want)
			}
		})
	}
}
