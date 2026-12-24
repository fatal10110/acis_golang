package event

// CharacterInfoChanged reports that the character's own and its observers'
// full views of it are stale.
type CharacterInfoChanged struct{}

// SkillListChanged reports that the skills the character knows changed.
type SkillListChanged struct{}

// AutoShotEnded reports that the shot item ItemID no longer fires by itself.
type AutoShotEnded struct{ ItemID int32 }

// ShortcutsReplaced reports that the character's shortcut bar was replaced
// whole.
type ShortcutsReplaced struct{}

// ClassSwitched reports that another class of the character took the place of
// the one it played.
type ClassSwitched struct{}

// SkillReusesReplaced reports that the character's skill reuse timers were
// replaced whole.
type SkillReusesReplaced struct{}

// AcademyGraduated reports that the character graduated from its clan's
// academy, which earned the clan Points of reputation, and is about to leave
// the clan. MemberIDs are the members online once it was off the roster.
type AcademyGraduated struct {
	MemberIDs []int32
	Points    int
}

// OccupationChanged reports that the character took another occupation, of
// tier Tier, in place of the one it played.
type OccupationChanged struct{ Tier int }

// SkillsRewarded reports that the character was granted the skills its class
// and level make available. Before holds the levels, by skill id, it knew until
// then.
type SkillsRewarded struct{ Before map[int]int }

func (CharacterInfoChanged) event() {}
func (SkillListChanged) event()     {}
func (AcademyGraduated) event()     {}
func (OccupationChanged) event()    {}
func (SkillsRewarded) event()       {}
func (AutoShotEnded) event()        {}
func (ShortcutsReplaced) event()    {}
func (ClassSwitched) event()        {}
func (SkillReusesReplaced) event()  {}
