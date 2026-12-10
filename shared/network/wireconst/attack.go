package wireconst

// The flag bits of one hit in an Attack packet.
const (
	// AttackHitSoulshot marks a hit using a soulshot charge.
	AttackHitSoulshot = 0x10
	// AttackHitCritical marks a critical hit.
	AttackHitCritical = 0x20
	// AttackHitShield marks a shield-blocked hit.
	AttackHitShield = 0x40
	// AttackHitMiss marks an evaded hit.
	AttackHitMiss = 0x80
)
