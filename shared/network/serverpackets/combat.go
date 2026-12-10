package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// AutoAttackStart reports a creature entering its attack stance.
type AutoAttackStart struct {
	ObjectID int32
}

// EncodeAutoAttackStart writes an AutoAttackStart payload.
func EncodeAutoAttackStart(w *wire.Writer, p AutoAttackStart) {
	encodeObjectID(w, opcode.GameServerAutoAttackStart, p.ObjectID)
}

// DecodeAutoAttackStart parses an AutoAttackStart payload.
func DecodeAutoAttackStart(payload []byte) (AutoAttackStart, error) {
	id, err := decodeObjectID("AutoAttackStart", opcode.GameServerAutoAttackStart, payload)
	return AutoAttackStart{ObjectID: id}, err
}

// AutoAttackStop reports a creature leaving its attack stance.
type AutoAttackStop struct {
	ObjectID int32
}

// EncodeAutoAttackStop writes an AutoAttackStop payload.
func EncodeAutoAttackStop(w *wire.Writer, p AutoAttackStop) {
	encodeObjectID(w, opcode.GameServerAutoAttackStop, p.ObjectID)
}

// DecodeAutoAttackStop parses an AutoAttackStop payload.
func DecodeAutoAttackStop(payload []byte) (AutoAttackStop, error) {
	id, err := decodeObjectID("AutoAttackStop", opcode.GameServerAutoAttackStop, payload)
	return AutoAttackStop{ObjectID: id}, err
}

// SkillCastObject is one caster or target endpoint in a skill animation
// packet.
type SkillCastObject struct {
	ObjectID int32
	Location location.Location
}

// MagicSkillUse starts a cast animation.
type MagicSkillUse struct {
	Caster  SkillCastObject
	Target  SkillCastObject
	SkillID int32
	Level   int32
	// HitTime and ReuseDelay are in milliseconds.
	HitTime    int32
	ReuseDelay int32
	// Success adds a two-byte zero field after the flag.
	Success bool
}

// EncodeMagicSkillUse writes a MagicSkillUse payload.
func EncodeMagicSkillUse(w *wire.Writer, p MagicSkillUse) {
	w.WriteUint8(opcode.GameServerMagicSkillUse)
	w.WriteInt32(p.Caster.ObjectID)
	w.WriteInt32(p.Target.ObjectID)
	w.WriteInt32(p.SkillID)
	w.WriteInt32(p.Level)
	w.WriteInt32(p.HitTime)
	w.WriteInt32(p.ReuseDelay)
	writeLocation(w, p.Caster.Location)
	w.WriteInt32(wire.BoolInt32(p.Success))
	if p.Success {
		w.WriteUint16(0)
	}
	writeLocation(w, p.Target.Location)
}

// DecodeMagicSkillUse parses a MagicSkillUse payload.
func DecodeMagicSkillUse(payload []byte) (MagicSkillUse, error) {
	r := newReader("MagicSkillUse", opcode.GameServerMagicSkillUse, payload)
	var p MagicSkillUse
	p.Caster.ObjectID = r.ReadInt32()
	p.Target.ObjectID = r.ReadInt32()
	p.SkillID = r.ReadInt32()
	p.Level = r.ReadInt32()
	p.HitTime = r.ReadInt32()
	p.ReuseDelay = r.ReadInt32()
	p.Caster.Location = r.location()
	p.Success = r.flag()
	if p.Success {
		if got := r.ReadUint16(); got != 0 {
			r.fail("fixed field holds %d, want 0", got)
		}
	}
	p.Target.Location = r.location()
	return decoded(&r, p)
}

// MagicSkillLaunched names the targets a cast reached.
type MagicSkillLaunched struct {
	ObjectID  int32
	SkillID   int32
	Level     int32
	TargetIDs []int32
}

// EncodeMagicSkillLaunched writes a MagicSkillLaunched payload. With no
// target the zero count is followed by one zero int32.
func EncodeMagicSkillLaunched(w *wire.Writer, p MagicSkillLaunched) {
	w.WriteUint8(opcode.GameServerMagicSkillLaunched)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.SkillID)
	w.WriteInt32(p.Level)
	w.WriteInt32(int32(len(p.TargetIDs)))
	if len(p.TargetIDs) == 0 {
		w.WriteInt32(0)
		return
	}
	for _, id := range p.TargetIDs {
		w.WriteInt32(id)
	}
}

// DecodeMagicSkillLaunched parses a MagicSkillLaunched payload.
func DecodeMagicSkillLaunched(payload []byte) (MagicSkillLaunched, error) {
	r := newReader("MagicSkillLaunched", opcode.GameServerMagicSkillLaunched, payload)
	p := MagicSkillLaunched{ObjectID: r.ReadInt32(), SkillID: r.ReadInt32(), Level: r.ReadInt32()}
	if n := r.count(4); n > 0 {
		p.TargetIDs = make([]int32, n)
		for i := range p.TargetIDs {
			p.TargetIDs[i] = r.ReadInt32()
		}
	} else {
		r.fixed(0)
	}
	return decoded(&r, p)
}

// MagicSkillCanceled stops a cast animation.
type MagicSkillCanceled struct {
	ObjectID int32
}

// EncodeMagicSkillCanceled writes a MagicSkillCanceled payload.
func EncodeMagicSkillCanceled(w *wire.Writer, p MagicSkillCanceled) {
	encodeObjectID(w, opcode.GameServerMagicSkillCanceled, p.ObjectID)
}

// DecodeMagicSkillCanceled parses a MagicSkillCanceled payload.
func DecodeMagicSkillCanceled(payload []byte) (MagicSkillCanceled, error) {
	id, err := decodeObjectID("MagicSkillCanceled", opcode.GameServerMagicSkillCanceled, payload)
	return MagicSkillCanceled{ObjectID: id}, err
}

// SetupGauge shows a cast or progress bar.
type SetupGauge struct {
	Color wireconst.GaugeColor
	// CurrentTime and MaxTime are in milliseconds.
	CurrentTime int32
	MaxTime     int32
}

// EncodeSetupGauge writes a SetupGauge payload.
func EncodeSetupGauge(w *wire.Writer, p SetupGauge) {
	w.WriteUint8(opcode.GameServerSetupGauge)
	w.WriteInt32(int32(p.Color))
	w.WriteInt32(p.CurrentTime)
	w.WriteInt32(p.MaxTime)
}

// DecodeSetupGauge parses a SetupGauge payload.
func DecodeSetupGauge(payload []byte) (SetupGauge, error) {
	r := newReader("SetupGauge", opcode.GameServerSetupGauge, payload)
	return decoded(&r, SetupGauge{Color: wireconst.GaugeColor(r.ReadInt32()), CurrentTime: r.ReadInt32(), MaxTime: r.ReadInt32()})
}
