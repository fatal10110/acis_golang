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

func (CharacterInfoChanged) event() {}
func (SkillListChanged) event()     {}
func (AutoShotEnded) event()        {}
func (ShortcutsReplaced) event()    {}
func (ClassSwitched) event()        {}
func (SkillReusesReplaced) event()  {}
