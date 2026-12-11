package creaturestat

import (
	"github.com/fatal10110/acis_golang/shared/skill/funcs"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// Kind is a kind of creature, as far as its builtin stat steps differ.
type Kind uint8

const (
	// Player is a player character.
	Player Kind = iota + 1
	// NPC is a non-player creature.
	NPC
	// Summon is a pet or a servitor.
	Summon
)

// Builtin returns the static, attribute-driven finalize step the chain of a
// kind creature runs for s, or nil for a stat that has none. Every kind runs
// the same steps, to which a player adds those of CP and of the six base
// attributes (its henna bonuses).
func Builtin(kind Kind, s stat.Stat) funcs.Func {
	switch s {
	case stat.MaxHP:
		return funcs.MaxHpMul
	case stat.MaxMP:
		return funcs.MaxMpMul
	case stat.RegenerateHPRate:
		return funcs.RegenHpMul
	case stat.RegenerateMPRate:
		return funcs.RegenMpMul
	case stat.PowerAttack:
		return funcs.PAtkMod
	case stat.PowerDefence:
		return funcs.PDefMod
	case stat.MagicAttack:
		return funcs.MAtkMod
	case stat.MagicDefence:
		return funcs.MDefMod
	case stat.PowerAttackSpeed:
		return funcs.PAtkSpeed
	case stat.MagicAttackSpeed:
		return funcs.MAtkSpeed
	case stat.AccuracyCombat:
		return funcs.AtkAccuracy
	case stat.EvasionRate:
		return funcs.AtkEvasion
	case stat.CriticalRate:
		return funcs.AtkCritical
	case stat.MCriticalRate:
		return funcs.MAtkCritical
	case stat.RunSpeed:
		return funcs.MoveSpeed
	}
	if kind != Player {
		return nil
	}
	switch s {
	case stat.MaxCP:
		return funcs.MaxCpMul
	case stat.RegenerateCPRate:
		return funcs.RegenCpMul
	case stat.StatSTR:
		return funcs.HennaSTR
	case stat.StatCON:
		return funcs.HennaCON
	case stat.StatDEX:
		return funcs.HennaDEX
	case stat.StatINT:
		return funcs.HennaINT
	case stat.StatWIT:
		return funcs.HennaWIT
	case stat.StatMEN:
		return funcs.HennaMEN
	default:
		return nil
	}
}
