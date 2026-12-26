package dialog

import "strconv"

// ThirdClassRequiredPage is the page a trainer opens instead of its enchant
// skill list for a talker short of a third profession.
const ThirdClassRequiredPage = "<html><body> You must have 3rd class change quest completed.</body></html>"

// NoSkillsPage is the page this NPC opens instead of a skill list for a
// talker whose profession it does not train: trainer/<npcId>-noskills.htm
// as is, or a "My html is missing" notice naming it.
func (s Speaker) NoSkillsPage(pages Pages) string {
	path := "data/html/trainer/" + strconv.Itoa(s.npcID()) + "-noskills.htm"
	if page, ok := pages.Get(path); ok {
		return page
	}
	return "<html><body>My html is missing:<br>" + path + "</body></html>"
}
