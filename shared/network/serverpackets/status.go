package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// RelationChanged recolors a playable's name and relation icon for one
// recipient.
type RelationChanged struct {
	ObjectID int32
	// Relation is the relation bit mask.
	Relation int32
	// IsAutoAttackable is whether the recipient may auto-attack it.
	IsAutoAttackable bool
	Karma            int32
	PvPFlag          int32
}

// EncodeRelationChanged writes a RelationChanged payload.
func EncodeRelationChanged(w *wire.Writer, p RelationChanged) {
	w.WriteUint8(opcode.GameServerRelationChanged)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(p.Relation)
	w.WriteInt32(wire.BoolInt32(p.IsAutoAttackable))
	w.WriteInt32(p.Karma)
	w.WriteInt32(p.PvPFlag)
}

// DecodeRelationChanged parses a RelationChanged payload.
func DecodeRelationChanged(payload []byte) (RelationChanged, error) {
	r := newReader("RelationChanged", opcode.GameServerRelationChanged, payload)
	p := RelationChanged{ObjectID: r.ReadInt32(), Relation: r.ReadInt32(), IsAutoAttackable: r.flag(), Karma: r.ReadInt32(), PvPFlag: r.ReadInt32()}
	return decoded(&r, p)
}

// EtcStatusUpdate is the miscellaneous status flags of the client status
// window.
type EtcStatusUpdate struct {
	Charges           int32
	WeightPenalty     int32
	Blocked           bool
	DangerArea        bool
	GradePenalty      bool
	CharmOfCourage    bool
	DeathPenaltyLevel int32
}

// EncodeEtcStatusUpdate writes an EtcStatusUpdate payload.
func EncodeEtcStatusUpdate(w *wire.Writer, p EtcStatusUpdate) {
	w.WriteUint8(opcode.GameServerEtcStatusUpdate)
	w.WriteInt32(p.Charges)
	w.WriteInt32(p.WeightPenalty)
	w.WriteInt32(wire.BoolInt32(p.Blocked))
	w.WriteInt32(wire.BoolInt32(p.DangerArea))
	w.WriteInt32(wire.BoolInt32(p.GradePenalty))
	w.WriteInt32(wire.BoolInt32(p.CharmOfCourage))
	w.WriteInt32(p.DeathPenaltyLevel)
}

// DecodeEtcStatusUpdate parses an EtcStatusUpdate payload.
func DecodeEtcStatusUpdate(payload []byte) (EtcStatusUpdate, error) {
	r := newReader("EtcStatusUpdate", opcode.GameServerEtcStatusUpdate, payload)
	p := EtcStatusUpdate{Charges: r.ReadInt32(), WeightPenalty: r.ReadInt32()}
	p.Blocked = r.flag()
	p.DangerArea = r.flag()
	p.GradePenalty = r.flag()
	p.CharmOfCourage = r.flag()
	p.DeathPenaltyLevel = r.ReadInt32()
	return decoded(&r, p)
}

// EffectIcon is one effect icon as the client lists it.
type EffectIcon struct {
	SkillID int32
	Level   uint16
	// Seconds is the time left, -1 for an effect that does not run out.
	Seconds int32
}

// effectIconSize is the wire size of one EffectIcon.
const effectIconSize = 10

func writeEffectIcon(w *wire.Writer, e EffectIcon) {
	w.WriteInt32(e.SkillID)
	w.WriteUint16(e.Level)
	w.WriteInt32(e.Seconds)
}

func (r *reader) effectIcon() EffectIcon {
	return EffectIcon{SkillID: r.ReadInt32(), Level: r.ReadUint16(), Seconds: r.ReadInt32()}
}

// AbnormalStatusUpdate is the character's active effect icons.
type AbnormalStatusUpdate struct {
	// Effects holds at most 65535 icons, the count the wire carries.
	Effects []EffectIcon
}

// EncodeAbnormalStatusUpdate writes an AbnormalStatusUpdate payload.
func EncodeAbnormalStatusUpdate(w *wire.Writer, p AbnormalStatusUpdate) {
	w.WriteUint8(opcode.GameServerAbnormalStatusUpdate)
	w.WriteUint16(uint16(len(p.Effects)))
	for _, e := range p.Effects {
		writeEffectIcon(w, e)
	}
}

// DecodeAbnormalStatusUpdate parses an AbnormalStatusUpdate payload.
func DecodeAbnormalStatusUpdate(payload []byte) (AbnormalStatusUpdate, error) {
	r := newReader("AbnormalStatusUpdate", opcode.GameServerAbnormalStatusUpdate, payload)
	var p AbnormalStatusUpdate
	if n := r.count16(effectIconSize); n > 0 {
		p.Effects = make([]EffectIcon, n)
		for i := range p.Effects {
			p.Effects[i] = r.effectIcon()
		}
	}
	return decoded(&r, p)
}

// ShortBuffStatusUpdate is the short buff icon.
type ShortBuffStatusUpdate struct {
	SkillID  int32
	Level    int32
	Duration int32
}

// EncodeShortBuffStatusUpdate writes a ShortBuffStatusUpdate payload.
func EncodeShortBuffStatusUpdate(w *wire.Writer, p ShortBuffStatusUpdate) {
	w.WriteUint8(opcode.GameServerShortBuffStatusUpdate)
	w.WriteInt32(p.SkillID)
	w.WriteInt32(p.Level)
	w.WriteInt32(p.Duration)
}

// DecodeShortBuffStatusUpdate parses a ShortBuffStatusUpdate payload.
func DecodeShortBuffStatusUpdate(payload []byte) (ShortBuffStatusUpdate, error) {
	r := newReader("ShortBuffStatusUpdate", opcode.GameServerShortBuffStatusUpdate, payload)
	return decoded(&r, ShortBuffStatusUpdate{SkillID: r.ReadInt32(), Level: r.ReadInt32(), Duration: r.ReadInt32()})
}

// PartySpelled is the effect icons a party sees of one member or of a
// member's summon.
type PartySpelled struct {
	// Kind says what ObjectID is: a player, a pet or a servitor.
	Kind     int32
	ObjectID int32
	Effects  []EffectIcon
}

// EncodePartySpelled writes a PartySpelled payload.
func EncodePartySpelled(w *wire.Writer, p PartySpelled) {
	w.WriteUint8(opcode.GameServerPartySpelled)
	w.WriteInt32(p.Kind)
	w.WriteInt32(p.ObjectID)
	w.WriteInt32(int32(len(p.Effects)))
	for _, e := range p.Effects {
		writeEffectIcon(w, e)
	}
}

// DecodePartySpelled parses a PartySpelled payload.
func DecodePartySpelled(payload []byte) (PartySpelled, error) {
	r := newReader("PartySpelled", opcode.GameServerPartySpelled, payload)
	p := PartySpelled{Kind: r.ReadInt32(), ObjectID: r.ReadInt32()}
	if n := r.count(effectIconSize); n > 0 {
		p.Effects = make([]EffectIcon, n)
		for i := range p.Effects {
			p.Effects[i] = r.effectIcon()
		}
	}
	return decoded(&r, p)
}
