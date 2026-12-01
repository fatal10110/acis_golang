package player

import "github.com/fatal10110/acis_golang/internal/gameserver/model/actor/playerinfo"

// crystallizeSkillID is the skill that lets a character crystallize items.
const crystallizeSkillID = 248

// body reads the visible state UserInfo and CharInfo share; resources is
// the caller's single ResourceValues read.
func (c *Character) body(resources Resources) playerinfo.Body {
	x, y, z := c.Position()
	face, hairStyle, hairColor := c.Appearance()
	bait := c.FishingBait()
	return playerinfo.Body{
		ObjectID:            c.ObjectID(),
		Name:                c.CharacterName(),
		Title:               c.Title(),
		X:                   x,
		Y:                   y,
		Z:                   z,
		Heading:             c.CurrentHeading(),
		Race:                int(c.Race),
		Sex:                 int(c.Sex()),
		VisibleClassID:      c.VisibleBaseClassID(),
		ClassID:             c.ClassID(),
		Face:                face,
		HairStyle:           hairStyle,
		HairColor:           hairColor,
		ClanID:              c.ClanID(),
		PledgeClass:         c.PledgeClass(),
		PvPFlag:             int(c.PvPFlagState()),
		MAtkSpd:             c.MagicAttackSpeed(),
		PAtkSpd:             c.AttackSpeed(),
		RunSpd:              c.BaseRunSpeed(),
		WalkSpd:             c.BaseWalkSpeed(),
		SwimSpd:             c.BaseSwimSpeed(),
		Flying:              c.Flying(),
		Running:             c.Running(),
		MoveMultiplier:      c.MovementSpeedMultiplier(),
		AtkSpdMultiplier:    c.AttackSpeedMultiplier(),
		CollisionRadius:     c.CollisionRadius(),
		CollisionHeight:     c.CollisionHeight(),
		MountType:           c.MountType(),
		OperateType:         int32(c.OperateType()),
		CubicIDs:            c.CubicIDs(),
		PartyRoom:           c.PartyRoom(),
		AbnormalEffect:      c.AbnormalEffect(),
		RecommendationsLeft: c.RecommendationsLeft(),
		RecommendationsHave: c.RecommendationsHave(),
		MaxCP:               resources.MaxCP,
		CurrentCP:           resources.CurrentCP,
		DuelTeam:            c.DuelTeam(),
		Noble:               c.IsNoble(),
		Hero:                c.IsHero(),
		Fishing:             c.Fishing(),
		BaitX:               bait.X,
		BaitY:               bait.Y,
		BaitZ:               bait.Z,
		NameColor:           c.NameColor(),
		TitleColor:          c.TitleColor(),
		CursedWeaponStage:   c.CursedWeaponStage(),
	}
}

// CharInfo reads c as other players' clients draw it.
func (c *Character) CharInfo() playerinfo.Char {
	return playerinfo.Char{
		Body:         c.body(c.ResourceValues()),
		BoatObjectID: c.BoatObjectID(),
		Karma:        c.Karma(),
		Standing:     c.Standing(),
		InCombat:     c.InCombat(),
		AlikeDead:    c.AlikeDead(),
	}
}

// UserInfo reads c's own status window.
func (c *Character) UserInfo() playerinfo.User {
	resources := c.ResourceValues()
	progression := c.ProgressionValues()
	siegeState := c.SiegeState()
	u := playerinfo.User{
		Body:           c.body(resources),
		STR:            c.STR(),
		DEX:            c.DEX(),
		CON:            c.CON(),
		INT:            c.INT(),
		WIT:            c.WIT(),
		MEN:            c.MEN(),
		MaxHP:          resources.MaxHP,
		CurrentHP:      resources.CurrentHP,
		MaxMP:          resources.MaxMP,
		CurrentMP:      resources.CurrentMP,
		Level:          progression.CharLevel,
		Exp:            progression.Exp,
		SP:             progression.SP,
		Karma:          progression.Karma,
		PKKills:        progression.PKKills,
		PvPKills:       progression.PvPKills,
		CurrentWeight:  c.CurrentWeight(),
		WeightLimit:    c.WeightLimit(),
		PAtk:           c.PAtk(),
		PDef:           c.PDef(),
		MAtk:           c.MAtk(),
		MDef:           c.MDef(),
		Evasion:        c.Evasion(),
		Accuracy:       c.Accuracy(),
		CriticalRate:   c.CriticalRate(),
		SiegeAttacker:  siegeState == SiegeStateAttacker,
		SiegeDefender:  siegeState == SiegeStateDefender,
		CanCrystallize: c.HasSkill(crystallizeSkillID),
		Invisible:      c.Invisible(),
		MountNPCID:     c.MountNPCID(),
		InventoryLimit: c.InventoryLimit(),
	}
	if form := c.Polymorph(); form != nil {
		u.Morphed, u.MorphName = true, form.Name
	}
	return u
}

// MorphInfo reads c drawn as form.
func (c *Character) MorphInfo(form NPCForm) playerinfo.Morph {
	x, y, z := c.Position()
	return playerinfo.Morph{
		ObjectID:         c.ObjectID(),
		X:                x,
		Y:                y,
		Z:                z,
		Heading:          c.CurrentHeading(),
		MAtkSpd:          c.MagicAttackSpeed(),
		PAtkSpd:          c.AttackSpeed(),
		RunSpd:           c.BaseRunSpeed(),
		WalkSpd:          c.BaseWalkSpeed(),
		SwimSpd:          c.BaseSwimSpeed(),
		MoveMultiplier:   c.MovementSpeedMultiplier(),
		AtkSpdMultiplier: c.AttackSpeedMultiplier(),
		Running:          c.Running(),
		InCombat:         c.InCombat(),
		AlikeDead:        c.AlikeDead(),
		AbnormalEffect:   c.AbnormalEffect(),
		MoveType:         int(c.MoveType()),
		NPCID:            form.NPCID,
		RightHand:        form.RightHand,
		LeftHand:         form.LeftHand,
		CollisionRadius:  form.CollisionRadius,
		CollisionHeight:  form.CollisionHeight,
	}
}

// SelectedInfo reads c as the selection screen enters the world with it.
func (c *Character) SelectedInfo() playerinfo.Selected {
	x, y, z := c.Position()
	resources := c.ResourceValues()
	return playerinfo.Selected{
		ObjectID:  c.ObjectID(),
		Name:      c.CharacterName(),
		Title:     c.Title(),
		ClanID:    c.ClanID(),
		Sex:       int(c.Sex()),
		Race:      int(c.Race),
		ClassID:   c.ClassID(),
		X:         x,
		Y:         y,
		Z:         z,
		CurrentHP: resources.CurrentHP,
		CurrentMP: resources.CurrentMP,
		Level:     c.CharLevel,
		Exp:       c.Exp,
		SP:        c.SP,
		Karma:     c.Karma(),
		PKKills:   c.PKKills,
		STR:       c.STR(),
		DEX:       c.DEX(),
		CON:       c.CON(),
		INT:       c.INT(),
		WIT:       c.WIT(),
		MEN:       c.MEN(),
	}
}

// StorageLimits reads the slot capacity of each of c's storages.
func (c *Character) StorageLimits() playerinfo.StorageLimits {
	return playerinfo.StorageLimits{
		Inventory:    c.InventoryLimit(),
		Warehouse:    c.WarehouseLimit(),
		Freight:      c.FreightLimit(),
		PrivateSell:  c.PrivateSellStoreLimit(),
		PrivateBuy:   c.PrivateBuyStoreLimit(),
		DwarfRecipe:  c.DwarfRecipeLimit(),
		CommonRecipe: c.CommonRecipeLimit(),
	}
}
