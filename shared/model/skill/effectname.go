package skill

// effectNames are the names an <effect> element may carry: the effects the
// server builds. A skill or item whose effect names anything else is
// rejected when it loads.
var effectNames = map[string]struct{}{
	"AbortCast": {}, "Betray": {}, "BigHead": {}, "BlockBuff": {}, "BlockDebuff": {}, "Bluff": {},
	"Buff": {}, "Cancel": {}, "CancelDebuff": {}, "ChameleonRest": {}, "ChanceSkillTrigger": {},
	"CharmOfCourage": {}, "CharmOfLuck": {}, "ClanGate": {}, "Confusion": {}, "DamOverTime": {},
	"Debuff": {}, "Distrust": {}, "FakeDeath": {}, "Fear": {}, "Fusion": {}, "Grow": {}, "Heal": {},
	"HealOverTime": {}, "ImmobileUntilAttacked": {}, "ImobileBuff": {}, "ImobilePetBuff": {},
	"IncreaseCharges": {}, "Invincible": {}, "ManaDamOverTime": {}, "ManaHeal": {},
	"ManaHealOverTime": {}, "Mute": {}, "Negate": {}, "NoblesseBless": {}, "Paralyze": {},
	"Petrification": {}, "PhoenixBless": {}, "PhysicalMute": {}, "PolearmTargetSingle": {},
	"ProtectionBlessing": {}, "RandomizeHate": {}, "Recovery": {}, "Relax": {}, "RemoveTarget": {},
	"Root": {}, "Seed": {}, "Signet": {}, "SignetAntiSummon": {}, "SignetMDam": {}, "SignetNoise": {},
	"SilenceMagicPhysical": {}, "SilentMove": {}, "Sleep": {}, "Spoil": {}, "Stun": {}, "StunSelf": {},
	"TargetMe": {}, "ThrowUp": {},
}

// KnownEffect reports whether name is the name of an effect the server
// builds. The match is exact.
func KnownEffect(name string) bool {
	_, ok := effectNames[name]
	return ok
}

// EffectNames returns every known effect name, in no particular order.
func EffectNames() []string {
	names := make([]string, 0, len(effectNames))
	for name := range effectNames {
		names = append(names, name)
	}
	return names
}
