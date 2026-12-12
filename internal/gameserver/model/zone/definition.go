package zone

import (
	"fmt"

	zonedata "github.com/fatal10110/acis_golang/shared/model/zone"
)

// FromDefinition builds the zone that acts on what d declares. Settings d
// does not carry keep the kind's defaults.
func FromDefinition(d *zonedata.Definition) (Kind, error) {
	switch d.Type {
	case zonedata.TypeArena:
		return NewArena(d.ID, d.Form), nil
	case zonedata.TypeBoss:
		z := NewBoss(d.ID, d.Form)
		apply(&z.BossSettings, d)
		return z, nil
	case zonedata.TypeCastleTeleport:
		z := NewCastleTeleport(d.ID, d.Form)
		apply(&z.CastleTeleportSettings, d)
		return z, nil
	case zonedata.TypeCastle:
		z := NewCastle(d.ID, d.Form)
		apply(&z.ResidenceSettings, d)
		return z, nil
	case zonedata.TypeClanHall:
		z := NewClanHall(d.ID, d.Form)
		apply(&z.ResidenceSettings, d)
		return z, nil
	case zonedata.TypeDamage:
		z := NewDamage(d.ID, d.Form)
		s := zonedata.DefaultDamage()
		apply(&s, d)
		z.TrapSettings, z.DamagePulse = s.TrapSettings, s.DamagePulse
		return z, nil
	case zonedata.TypeDerbyTrack:
		return NewDerbyTrack(d.ID, d.Form), nil
	case zonedata.TypeEffect:
		z := NewEffect(d.ID, d.Form)
		apply(&z.EffectSettings, d)
		z.SetEnabled(z.DefaultStatus)
		return z, nil
	case zonedata.TypeFishing:
		return NewFishing(d.ID, d.Form), nil
	case zonedata.TypeHQ:
		return NewHQ(d.ID, d.Form), nil
	case zonedata.TypeJail:
		return NewJail(d.ID, d.Form), nil
	case zonedata.TypeMotherTree:
		z := NewMotherTree(d.ID, d.Form)
		apply(&z.MotherTreeSettings, d)
		return z, nil
	case zonedata.TypeNoLanding:
		return NewNoLanding(d.ID, d.Form), nil
	case zonedata.TypeNoRestart:
		return NewNoRestart(d.ID, d.Form), nil
	case zonedata.TypeNoStore:
		return NewNoStore(d.ID, d.Form), nil
	case zonedata.TypeNoSummonFriend:
		return NewNoSummonFriend(d.ID, d.Form), nil
	case zonedata.TypeOlympiadStadium:
		z := NewOlympiad(d.ID, d.Form)
		z.Spawns = d.Spawns
		return z, nil
	case zonedata.TypePeace:
		return NewPeace(d.ID, d.Form), nil
	case zonedata.TypePrayer:
		return NewPrayer(d.ID, d.Form), nil
	case zonedata.TypeScript:
		return NewScript(d.ID, d.Form), nil
	case zonedata.TypeSiege:
		z := NewSiege(d.ID, d.Form)
		apply(&z.ResidenceSettings, d)
		return z, nil
	case zonedata.TypeSwamp:
		z := NewSwamp(d.ID, d.Form)
		s := zonedata.DefaultSwamp()
		apply(&s, d)
		z.TrapSettings, z.MoveBonus = s.TrapSettings, s.MoveBonus
		return z, nil
	case zonedata.TypeTown:
		z := NewTown(d.ID, d.Form)
		apply(&z.TownSettings, d)
		return z, nil
	case zonedata.TypeWater:
		return NewWater(d.ID, d.Form), nil
	default:
		return nil, fmt.Errorf("zone: no rules for zone type %s", d.Type)
	}
}

// apply overwrites dst with d's settings, when d carries settings of dst's
// type.
func apply[T zonedata.Settings](dst *T, d *zonedata.Definition) {
	if s, ok := d.Settings.(T); ok {
		*dst = s
	}
}
