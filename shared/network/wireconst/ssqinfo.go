package wireconst

// Seven-signs sky states SSQInfo carries.
const (
	SSQSkyRegular uint16 = 256
	SSQSkyDusk    uint16 = 257
	SSQSkyDawn    uint16 = 258
	SSQSkyRed     uint16 = 259
)

// The Seven Signs cabals.
const (
	SSQCabalNone = 0
	SSQCabalDusk = 1
	SSQCabalDawn = 2
)

// The Seven Signs seals.
const (
	SSQSealNone    = 0
	SSQSealAvarice = 1
	SSQSealGnosis  = 2
	SSQSealStrife  = 3
)

// The phases of a Seven Signs cycle, in their order.
const (
	SSQPeriodRecruiting     = 0
	SSQPeriodCompetition    = 1
	SSQPeriodResults        = 2
	SSQPeriodSealValidation = 3
)
