package network

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/fatal10110/acis_golang/internal/commons/textfmt"
	handleradmin "github.com/fatal10110/acis_golang/internal/gameserver/handler/admin"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/ai"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/attackable"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/npc"
	"github.com/fatal10110/acis_golang/internal/gameserver/model/actor/summon"
	"github.com/fatal10110/acis_golang/internal/gameserver/skill/stat"
	"github.com/fatal10110/acis_golang/internal/gameserver/world"
)

// npcInfoRefresh is the Refresh button the aggro and desire pages carry,
// reopening sub.
func npcInfoRefresh(sub string) string {
	return `<button value="Refresh" action="bypass -h admin_info ` + sub + `" width=65 height=19 back="L2UI_ch3.smallbutton2_over" fore="L2UI_ch3.smallbutton2">`
}

// adminNpcInfo answers //info [sub-command [args]] on the NPC obj, the
// instance inst: no argument or a page number opens a general page, and
// each sub-command its own page.
func (l *GameClientLink) adminNpcInfo(gm *livePlayer, obj world.Tracked, inst *npc.Instance, args []string) {
	send := func(file, page string) { l.sendFilePage(gm, 0, adminFile(file), page, 0) }
	if len(args) == 0 {
		send(npcGeneralFile(0), l.npcGeneralPage(obj, inst, 0))
		return
	}
	switch sub := args[0]; sub {
	case "ai":
		page := 0
		if len(args) > 1 {
			if n, err := strconv.ParseInt(args[1], 10, 32); err == nil {
				page = int(n)
			}
		}
		switch page {
		case 1:
			send(npcDefaultFile, l.npcDefaultPage(npcTemplateParamsContent(inst.Template)))
		case 2:
			send(npcDefaultFile, l.npcDefaultPage(l.npcSpawnParamsContent(obj)))
		case 3:
			send(npcDefaultFile, l.npcDefaultPage(npcScratchContent(obj)))
		default:
			// Any other page, and one that does not read as an int, is the
			// AI path.
			send(npcDefaultFile, l.npcDefaultPage(l.npcAIPathContent(inst.Template)))
		}
	case "aggro":
		send(npcDefaultFile, l.npcDefaultPage(npcAggroContent(obj)))
	case "desire":
		send(npcDefaultFile, l.npcDefaultPage(npcDesireContent(obj)))
	case "drop", "spoil":
		l.adminNpcDrops(gm, inst, sub == "drop", args[1:])
	case "script":
		send("npcinfo/script.htm", l.npcScriptPage(obj, inst.Template))
	case "shop":
		send(npcDefaultFile, l.npcDefaultPage(l.npcShopContent(inst)))
	case "skill":
		send(npcDefaultFile, l.npcDefaultPage(l.npcSkillContent(inst.Template)))
	case "spawn":
		send("npcinfo/spawn.htm", l.npcSpawnPage(gm, obj, inst))
	case "stat":
		send("npcinfo/stat.htm", l.npcStatPage(npcStatusOf(obj), inst.Template))
	default:
		page := 0
		if handleradmin.IsDigits(sub) {
			n, ok := textfmt.ParseInt32(sub)
			if !ok {
				// A page number past the int range aborts: the command
				// ends with nothing sent.
				l.log.Warn().Str("page", sub).Msg("admin: //info general page out of the int range")
				return
			}
			page = int(n)
		}
		send(npcGeneralFile(page), l.npcGeneralPage(obj, inst, page))
	}
}

// npcDefaultPage is npcinfo/default.htm showing content.
func (l *GameClientLink) npcDefaultPage(content string) string {
	return strings.ReplaceAll(l.adminPage(npcDefaultFile, true), "%content%", content)
}

// npcGeneralPage is general page index of NPC obj: page 1 its rewards,
// attack range, race and aggro clans, page 2 its behavior flags and
// residence, and any other index page 0, who it is and how it looks.
// npcDefaultFile is the admin page every //info list fills in.
const npcDefaultFile = "npcinfo/default.htm"

// npcGeneralFile is the admin page file of //info general page index.
func npcGeneralFile(index int) string {
	switch index {
	case 1, 2:
		return "npcinfo/general-" + strconv.Itoa(index) + ".htm"
	}
	return "npcinfo/general-0.htm"
}

func (l *GameClientLink) npcGeneralPage(obj world.Tracked, inst *npc.Instance, index int) string {
	t := inst.Template
	switch index {
	case 1:
		clans, ignored := "none", "none"
		if t.Clans != nil {
			clans = "[" + strings.Join(t.Clans, ", ") + "]"
		}
		if t.IgnoredIDs != nil {
			ignored = formatIntArray(t.IgnoredIDs)
		}
		return fillPage(l.adminPage(npcGeneralFile(1), true),
			"%exp%", textfmt.FormatDouble(t.RewardExp),
			"%sp%", textfmt.FormatDouble(t.RewardSp),
			"%baseAttackRange%", strconv.Itoa(t.BaseAttackRange),
			"%baseDamageRange%", formatIntArray(t.BaseDamageRange),
			"%baseRandomDamage%", strconv.Itoa(t.BaseRandomDamage),
			"%race%", t.Race.EnumName(),
			"%clan%", clans,
			"%clanRange%", strconv.Itoa(t.ClanRange),
			"%ignoredIds%", ignored,
		)
	case 2:
		return fillPage(l.adminPage(npcGeneralFile(2), true),
			"%isUndying%", strconv.FormatBool(t.Undying),
			"%canBeAttacked%", strconv.FormatBool(t.CanBeAttacked),
			"%isNoSleepMode%", strconv.FormatBool(t.NoSleepMode),
			"%aggroRange%", strconv.Itoa(t.AggroRange),
			"%canMove%", strconv.FormatBool(t.CanMove),
			"%isSeedable%", strconv.FormatBool(t.Seedable),
			"%residence%", l.npcResidenceName(inst),
		)
	default:
		return fillPage(l.adminPage(npcGeneralFile(0), true),
			"%objectId%", strconv.Itoa(int(obj.ObjectID())),
			"%npcId%", strconv.Itoa(t.ID),
			"%idTemplate%", strconv.Itoa(t.TemplateID),
			"%name%", t.Name,
			"%title%", t.Title,
			"%alias%", t.Alias,
			"%usingServerSideName%", strconv.FormatBool(t.UsingServerSideName),
			"%usingServerSideTitle%", strconv.FormatBool(t.UsingServerSideTitle),
			"%type%", npcClassName(inst),
			"%level%", strconv.Itoa(t.Level),
			"%radius%", textfmt.FormatDouble(t.CollisionRadius),
			"%height%", textfmt.FormatDouble(t.CollisionHeight),
			"%hitTimeFactor%", textfmt.FormatDouble(t.HitTimeFactor),
			"%rHand%", strconv.Itoa(t.RightHand),
			"%lHand%", strconv.Itoa(t.LeftHand),
		)
	}
}

// npcClassName is the instance class name admin pages print for an NPC of
// inst: the one its template type names.
func npcClassName(inst *npc.Instance) string {
	if inst.Kind != npc.KindUnknown {
		return inst.Kind.String()
	}
	return inst.Template.Type
}

// npcResidenceName names the residence the NPC inst serves (see
// npcResidence), or "none".
func (l *GameClientLink) npcResidenceName(inst *npc.Instance) string {
	switch c, h := l.npcResidence(inst); {
	case c != nil:
		return c.Name
	case h != nil:
		return h.Name
	}
	return "none"
}

// formatIntArray formats v as a bracketed, comma-separated list: "[1, 2]",
// "null" for no array.
func formatIntArray(v []int) string {
	if v == nil {
		return "null"
	}
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// npcStatus is the live status an NPC stat page reads.
type npcStatus interface {
	HP() float64
	MaxHPValue() float64
	MPValue() float64
	MaxMPValue() float64
	PAtk() float64
	MAtk() float64
	PDef() float64
	MDef() float64
	Evasion() int
	MoveSpeed() float64
	AttackSpeed() int
	MagicAttackSpeed() int
	STR() int
	DEX() int
	CON() int
	INT() int
	WIT() int
	MEN() int
	CalcStat(s stat.Stat, base float64) float64
}

// npcStatusOf is the live status of the NPC obj: a decoration's or an
// effect point's fixed one, any other NPC's own.
func npcStatusOf(obj world.Tracked) npcStatus {
	switch o := obj.(type) {
	case *npc.Decoration:
		return o.Status()
	case *npc.EffectPoint:
		return o.Status()
	case npcStatus:
		return o
	}
	return nil
}

// npcStatPage is the stat page of an NPC of template t: its vitals,
// combat stats, base stats and element defences.
func (l *GameClientLink) npcStatPage(s npcStatus, t *npc.Template) string {
	itoa := strconv.Itoa
	element := func(res stat.Stat) string { return textfmt.FormatDouble(s.CalcStat(res, 1)) }
	return fillPage(l.adminPage("npcinfo/stat.htm", true),
		"%hp%", itoa(int(s.HP())),
		"%hpmax%", itoa(int(s.MaxHPValue())),
		"%mp%", itoa(int(s.MPValue())),
		"%mpmax%", itoa(int(s.MaxMPValue())),
		"%patk%", itoa(int(s.PAtk())),
		"%matk%", itoa(int(s.MAtk())),
		"%pdef%", itoa(int(s.PDef())),
		"%mdef%", itoa(int(s.MDef())),
		"%accu%", itoa(int(s.CalcStat(stat.AccuracyCombat, 0))),
		"%evas%", itoa(s.Evasion()),
		"%crit%", itoa(min(int(s.CalcStat(stat.CriticalRate, t.CritRate)), 500)),
		"%rspd%", itoa(int(s.MoveSpeed())),
		"%aspd%", itoa(s.AttackSpeed()),
		"%cspd%", itoa(s.MagicAttackSpeed()),
		"%str%", itoa(s.STR()),
		"%dex%", itoa(s.DEX()),
		"%con%", itoa(s.CON()),
		"%int%", itoa(s.INT()),
		"%wit%", itoa(s.WIT()),
		"%men%", itoa(s.MEN()),
		"%ele_fire%", element(stat.FireRes),
		"%ele_water%", element(stat.WaterRes),
		"%ele_wind%", element(stat.WindRes),
		"%ele_earth%", element(stat.EarthRes),
		"%ele_holy%", element(stat.HolyRes),
		"%ele_dark%", element(stat.DarkRes),
	)
}

// npcAggroContent lists the fifteen most hated attackers of NPC obj with
// the damage each dealt, most hated first. An NPC that is not attackable
// builds no aggro.
func npcAggroContent(obj world.Tracked) string {
	h, ok := obj.(*npc.Hostile)
	if !ok {
		return "This NPC can't build aggro towards targets.<br>" + npcInfoRefresh("aggro")
	}
	threats := h.AI().Threats().Snapshot()
	if len(threats) == 0 {
		return "This NPC's AggroList is empty.<br>" + npcInfoRefresh("aggro")
	}
	slices.SortStableFunc(threats, func(a, b attackable.Threat) int {
		if c := cmp.Compare(b.Hate, a.Hate); c != 0 {
			return c
		}
		return cmp.Compare(a.Attacker.ObjectID(), b.Attacker.ObjectID())
	})
	var b strings.Builder
	b.WriteString(npcInfoRefresh("aggro"))
	b.WriteString(`<br><table width="280"><tr><td><font color="LEVEL">Attacker</font></td><td><font color="LEVEL">Damage</font></td><td><font color="LEVEL">Hate</font></td></tr>`)
	for _, th := range threats[:min(len(threats), 15)] {
		b.WriteString("<tr><td>" + attackerName(th.Attacker) + "</td><td>" + textfmt.FormatDouble(th.Damage) + "</td><td>" + textfmt.FormatDouble(th.Hate) + "</td></tr>")
	}
	b.WriteString(`</table><img src="L2UI.SquareGray" width=280 height=1>`)
	return b.String()
}

// attackerName is the name an admin page prints for c: an unnamed summon
// has none, which the page prints as "null".
func attackerName(c attackable.Combatant) string {
	if s, ok := c.(*summon.Actor); ok && !s.IsNamed() {
		return "null"
	}
	return c.CharacterName()
}

// desireHolder is an NPC whose AI queues desires.
type desireHolder interface {
	Desires() *ai.DesireQueue
}

// npcDesireContent lists every desire the AI of NPC obj holds with its
// weight. A decoration or an effect point runs no AI and holds none.
func npcDesireContent(obj world.Tracked) string {
	var desires []ai.Desire
	switch o := obj.(type) {
	case *npc.Hostile:
		desires = o.AI().Desires().Snapshot()
	case desireHolder:
		desires = o.Desires().Snapshot()
	}
	if len(desires) == 0 {
		return "This NPC's Desires are empty.<br>" + npcInfoRefresh("desire")
	}
	var b strings.Builder
	b.WriteString(npcInfoRefresh("desire"))
	b.WriteString(`<br><table width="280"><tr><td><font color="LEVEL">Type</font></td><td><font color="LEVEL">Weight</font></td></tr>`)
	for _, d := range desires {
		b.WriteString("<tr><td>" + d.Kind.EnumName() + "</td><td>" + textfmt.FormatDouble(d.Weight) + "</td></tr>")
	}
	b.WriteString(`</table><img src="L2UI.SquareGray" width=280 height=1>`)
	return b.String()
}
