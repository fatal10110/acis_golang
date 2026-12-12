package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/model/location"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// attackHitSize is the wire size of one AttackHit after the first.
const attackHitSize = 9

// AttackHit is one target's share of an attack. Flags combines the wireconst
// AttackHit bits.
type AttackHit struct {
	TargetID int32
	Damage   int32
	Flags    uint8
}

// Attack is one physical attack swing by an actor standing at At. An attack
// with no hits is the opcode alone and carries neither the attacker nor its
// position.
type Attack struct {
	AttackerID int32
	At         location.Location
	Hits       []AttackHit
}

// EncodeAttack writes an Attack payload.
func EncodeAttack(w *wire.Writer, p Attack) {
	if len(p.Hits) == 0 {
		w.WriteUint8(opcode.GameServerAttack)
		return
	}
	EncodeAttackHead(w, p.AttackerID, &p.Hits[0], p.At, uint16(len(p.Hits)-1))
	for i := 1; i < len(p.Hits); i++ {
		EncodeAttackHit(w, &p.Hits[i])
	}
}

// EncodeAttackHead writes an Attack with hits up to its second hit: the
// attacker, its first hit, where it stands and how many hits follow, which
// the sender writes with EncodeAttackHit.
func EncodeAttackHead(w *wire.Writer, attackerID int32, first *AttackHit, at location.Location, rest uint16) {
	w.WriteUint8(opcode.GameServerAttack)
	w.WriteInt32(attackerID)
	EncodeAttackHit(w, first)
	writeLocation(w, at)
	w.WriteUint16(rest)
}

// EncodeAttackHit writes one hit of an Attack.
func EncodeAttackHit(w *wire.Writer, h *AttackHit) {
	w.WriteInt32(h.TargetID)
	w.WriteInt32(h.Damage)
	w.WriteUint8(h.Flags)
}

func (r *reader) attackHit() AttackHit {
	return AttackHit{TargetID: r.ReadInt32(), Damage: r.ReadInt32(), Flags: r.ReadUint8()}
}

// DecodeAttack parses an Attack payload.
func DecodeAttack(payload []byte) (Attack, error) {
	r := newReader("Attack", opcode.GameServerAttack, payload)
	if r.Remaining() == 0 {
		return decoded(&r, Attack{})
	}
	p := Attack{AttackerID: r.ReadInt32()}
	first := r.attackHit()
	p.At = r.location()
	n := r.count16(attackHitSize)
	p.Hits = make([]AttackHit, 1+n)
	p.Hits[0] = first
	for i := range n {
		p.Hits[1+i] = r.attackHit()
	}
	return decoded(&r, p)
}
