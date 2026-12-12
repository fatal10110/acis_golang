package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// MonRaceLanes is how many runners a MonRaceInfo carries, MonRaceSegments
// how many speed steps each runner's race is split in.
const (
	MonRaceLanes    = 8
	MonRaceSegments = 20
)

// Monster race track geometry: every lane starts at monRaceStartX and ends
// at monRaceEndX, on the lane's own y, all at monRaceZ.
const (
	monRaceStartX = 14107
	monRaceEndX   = 12080
	monRaceLaneY  = 181875
	monRaceLaneDY = 58
	monRaceZ      = -3566
)

// monRacePace is the field every lane carries before its speeds.
const monRacePace = 120

// MonRaceRunner is one lane of a monster race: the runner, its body and its
// speed over each segment.
type MonRaceRunner struct {
	ObjectID int32
	// NPCID is the runner's template id as the client knows it, offset by
	// 1000000.
	NPCID           int32
	CollisionHeight float64
	CollisionRadius float64
	Speeds          [MonRaceSegments]uint8
}

// MonRaceInfo is the monster race track's race state: its two phase codes
// and the runners in lane order. The track's geometry is part of the layout.
// Speeds are sent only while Code1 is 0, zeros otherwise.
type MonRaceInfo struct {
	Code1, Code2 int32
	Runners      [MonRaceLanes]MonRaceRunner
}

func monRaceLane(i int) int32 {
	return int32(monRaceLaneY + monRaceLaneDY*(MonRaceLanes-1-i))
}

// EncodeMonRaceInfo writes a MonRaceInfo payload.
func EncodeMonRaceInfo(w *wire.Writer, p MonRaceInfo) {
	w.WriteUint8(opcode.GameServerMonRaceInfo)
	w.WriteInt32(p.Code1)
	w.WriteInt32(p.Code2)
	w.WriteInt32(MonRaceLanes)
	for i := range p.Runners {
		r := &p.Runners[i]
		y := monRaceLane(i)
		w.WriteInt32(r.ObjectID)
		w.WriteInt32(r.NPCID)
		w.WriteInt32(monRaceStartX)
		w.WriteInt32(y)
		w.WriteInt32(monRaceZ)
		w.WriteInt32(monRaceEndX)
		w.WriteInt32(y)
		w.WriteInt32(monRaceZ)
		w.WriteFloat64(r.CollisionHeight)
		w.WriteFloat64(r.CollisionRadius)
		w.WriteInt32(monRacePace)
		for _, speed := range r.Speeds {
			if p.Code1 != 0 {
				speed = 0
			}
			w.WriteUint8(speed)
		}
		w.WriteInt32(0)
	}
}

// DecodeMonRaceInfo parses a MonRaceInfo payload.
func DecodeMonRaceInfo(payload []byte) (MonRaceInfo, error) {
	r := newReader("MonRaceInfo", opcode.GameServerMonRaceInfo, payload)
	p := MonRaceInfo{Code1: r.ReadInt32(), Code2: r.ReadInt32()}
	r.fixed(MonRaceLanes)
	for i := range p.Runners {
		runner := &p.Runners[i]
		y := monRaceLane(i)
		runner.ObjectID, runner.NPCID = r.ReadInt32(), r.ReadInt32()
		r.fixed(monRaceStartX)
		r.fixed(y)
		r.fixed(monRaceZ)
		r.fixed(monRaceEndX)
		r.fixed(y)
		r.fixed(monRaceZ)
		runner.CollisionHeight, runner.CollisionRadius = r.ReadFloat64(), r.ReadFloat64()
		r.fixed(monRacePace)
		for j := range runner.Speeds {
			if p.Code1 != 0 {
				r.fixedByte(0)
				continue
			}
			runner.Speeds[j] = r.ReadUint8()
		}
		r.fixed(0)
	}
	return decoded(&r, p)
}
