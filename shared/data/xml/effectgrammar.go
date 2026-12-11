package xml

import (
	"errors"
	"fmt"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
	"github.com/fatal10110/acis_golang/shared/model/skill"
	"github.com/fatal10110/acis_golang/shared/skill/stat"
)

// errNestedEffect rejects an <effect> inside an <effect>.
var errNestedEffect = errors.New("nested effects")

// readEffectTemplate reads an <effect> element's values into an effect
// template; skills and items share this grammar. vals holds the attributes
// after the caller's table resolution. stackType is never resolved: it is
// read as written.
func readEffectTemplate(vals map[string]string) (skill.EffectTemplate, error) {
	a := xmlread.NewValues(vals, "effect")
	name := a.Str("name")
	if err := a.Err(); err != nil {
		return skill.EffectTemplate{}, err
	}
	if name == "" {
		return skill.EffectTemplate{}, errors.New(`effect: attribute "name" is empty`)
	}
	if !skill.KnownEffect(name) {
		return skill.EffectTemplate{}, fmt.Errorf("effect: no effect implementation named %q", name)
	}
	a.Prefix = "effect " + name

	eff := skill.EffectTemplate{
		Name:             name,
		Value:            a.Float64("val"),
		Count:            int(a.Int32LiteralDefault("count", 1)),
		Time:             int(a.Int32LiteralDefault("time", 1)),
		Self:             a.Int32LiteralDefault("self", 0) == 1,
		Icon:             a.Int32LiteralDefault("noicon", 0) != 1,
		StackType:        a.StrDefault("stackType", "none"),
		StackOrder:       a.Float64Default("stackOrder", 0),
		EffectPower:      a.Float64Default("effectPower", -1),
		EffectPowerSet:   a.Has("effectPower"),
		EffectType:       a.StrDefault("effectType", ""),
		TriggeredID:      int(a.Int32Default("triggeredId", 0)),
		TriggeredLevel:   int(a.Int32Default("triggeredLevel", 1)),
		ChanceType:       a.StrDefault("chanceType", ""),
		ActivationChance: int(a.Int32Default("activationChance", -1)),
	}
	if a.Has("effectType") && !skill.KnownSkillType(eff.EffectType) {
		a.Fail(fmt.Errorf("attribute %q: unknown skill type %q", "effectType", eff.EffectType))
	}
	if a.Has("chanceType") {
		// A present chanceType must name a trigger; an empty one is not
		// "no trigger" but a malformed value.
		if _, ok, err := skill.ParseChanceCondition(eff.ChanceType, eff.ActivationChance); err != nil || !ok {
			a.Fail(fmt.Errorf("attribute %q: unknown trigger type %q", "chanceType", eff.ChanceType))
		}
	}
	if a.Has("abnormal") {
		mask, err := skill.ParseAbnormalEffect(a.Str("abnormal"))
		if err != nil {
			a.Fail(fmt.Errorf("attribute %q: %w", "abnormal", err))
		}
		eff.AbnormalEffect = mask
	}
	if err := a.Err(); err != nil {
		return skill.EffectTemplate{}, err
	}
	return eff, nil
}

// readFuncStat reads a stat func's required stat, which must name a known
// stat exactly as written.
func readFuncStat(a *xmlread.Values) string {
	name := a.Str("stat")
	if a.Err() != nil {
		return ""
	}
	if _, err := stat.ByName(name); err != nil {
		a.Fail(err)
		return ""
	}
	return xmlread.Intern(name)
}
