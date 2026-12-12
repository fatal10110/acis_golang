package wireconst

// AcquireSkillType is the trainer list mode sent in AcquireSkillList.
type AcquireSkillType int32

const (
	// AcquireSkillTypeUsual is the ordinary class trainer skill list.
	AcquireSkillTypeUsual AcquireSkillType = 0
	// AcquireSkillTypeFishing is the common/fishing skill list.
	AcquireSkillTypeFishing AcquireSkillType = 1
	// AcquireSkillTypeClan is the clan skill list.
	AcquireSkillTypeClan AcquireSkillType = 2
)

// The kinds of requirement an AcquireSkillInfo entry lists.
const (
	AcquireSkillRequirementFishing   = 4
	AcquireSkillRequirementSpellbook = 99
)
