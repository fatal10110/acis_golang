package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/event"
	"github.com/fatal10110/acis_golang/shared/model/location"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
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
	if len(s.Hits) == 0 {
		w := newWriter()
		layout.EncodeAttack(w, layout.Attack{})
		return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
	}
	rest, err := wire.Uint16Count(len(s.Hits) - 1)
	if err != nil {
		return wire.InvalidFrame(err)
	}
	w := newWriter()
	first := attackHit(s.Hits[0])
	layout.EncodeAttackHead(w, s.AttackerID, &first, location.Location{X: s.X, Y: s.Y, Z: s.Z}, rest)
	for _, hit := range s.Hits[1:] {
		row := attackHit(hit)
		layout.EncodeAttackHit(w, &row)
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func attackHit(h AttackHit) layout.AttackHit {
	return layout.AttackHit{TargetID: h.TargetID, Damage: int32(h.Damage), Flags: h.Flags}
}
