package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/network/wireconst"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

const (
	// OpcodeAttack is the wire opcode for a physical attack animation.
	OpcodeAttack = opcode.GameServerAttack

	// AttackHitSoulshot marks a hit using a soulshot charge.
	AttackHitSoulshot = wireconst.AttackHitSoulshot
	// AttackHitCritical marks a critical hit.
	AttackHitCritical = wireconst.AttackHitCritical
	// AttackHitShield marks a shield-blocked hit.
	AttackHitShield = wireconst.AttackHitShield
	// AttackHitMiss marks an evaded hit.
	AttackHitMiss = wireconst.AttackHitMiss
)

// AttackHit is one target entry in an Attack packet.
type AttackHit = event.AttackHit

// AttackSnapshot is the immutable data needed to broadcast one attack.
type AttackSnapshot = event.Attack

// FrameAttack builds an Attack packet as an owned frame.
func FrameAttack(s AttackSnapshot) wire.Frame {
	w := newFrameWriter(OpcodeAttack)
	if err := writeAttack(w, s); err != nil {
		releaseFrameWriter(w)
		return wire.InvalidFrame(err)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func writeAttack(w *wire.Writer, s AttackSnapshot) error {
	if len(s.Hits) == 0 {
		return nil
	}
	count, err := wire.Uint16Count(len(s.Hits) - 1)
	if err != nil {
		return err
	}

	first := s.Hits[0]
	w.WriteInt32(s.AttackerID)
	w.WriteInt32(first.TargetID)
	w.WriteInt32(int32(first.Damage))
	w.WriteUint8(first.Flags)
	w.WriteInt32(int32(s.X))
	w.WriteInt32(int32(s.Y))
	w.WriteInt32(int32(s.Z))
	w.WriteUint16(count)

	for _, hit := range s.Hits[1:] {
		w.WriteInt32(hit.TargetID)
		w.WriteInt32(int32(hit.Damage))
		w.WriteUint8(hit.Flags)
	}
	return nil
}
