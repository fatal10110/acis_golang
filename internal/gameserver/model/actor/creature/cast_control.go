package creature

// CastControl is the live cast controller surface a creature's damage and
// crowd-control paths drive. Its cancel broadcast and AI notification come
// from the controller's own event sink.
type CastControl interface {
	CastingNow() bool
	CurrentSkillIsMagic() bool
	// InterruptCast aborts the cast only while it is still inside its
	// interrupt window.
	InterruptCast()
	// StopCast aborts the cast unconditionally.
	StopCast()
	// InterruptCastOnDamage applies the damage cast-break rule with the
	// inputs of the creature taking the damage, never the attacker's.
	InterruptCastOnDamage(damage float64, men int, attackCancel func(float64) float64, roll int, immune bool) bool
}
