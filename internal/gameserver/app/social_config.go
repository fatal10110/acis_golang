package app

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/bbs"
	"github.com/fatal10110/acis_golang/internal/gameserver/castlemanor"
	"github.com/fatal10110/acis_golang/internal/gameserver/clan"
	"github.com/fatal10110/acis_golang/internal/gameserver/fishchamp"
	"github.com/fatal10110/acis_golang/internal/gameserver/lottery"
	"github.com/fatal10110/acis_golang/internal/gameserver/olympiad"
	"github.com/fatal10110/acis_golang/internal/gameserver/schemebuffer"
	"github.com/fatal10110/acis_golang/internal/gameserver/siege"
	"github.com/fatal10110/acis_golang/internal/gameserver/wedding"
)

// SocialConfig is the settings of the social and economy subsystems.
// Production reads it from the config files; the test harness builds it
// from its options. The petition and shop settings are GameplayConfig's.
type SocialConfig struct {
	Clan        clan.Config
	Siege       siege.Config
	CastleManor castlemanor.Config
	// HeroMinMatches is the matches a noble needs to be elected hero.
	HeroMinMatches      int
	Olympiad            olympiad.Config
	Lottery             lottery.Config
	FishingChampionship fishchamp.Config
	Wedding             wedding.Config
	SchemeBuffer        schemebuffer.Config
	Board               bbs.Config
	// ShowServerNews shows the server news page at login.
	ShowServerNews bool
}
