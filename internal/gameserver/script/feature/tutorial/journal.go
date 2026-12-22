package tutorial

// The tutorial and the newbie helper both write the tutorial's journal row:
// its quest name, the variables they share and the steps of a new
// character's first hunt are named here, so neither can drift from the
// other.
const (
	tutorialQuest = "Tutorial"

	varEx       = "Ex"       // the step reached, one of the ex values below
	varUCMemo   = "ucMemo"   // how far the enter-world steps have gone
	varGemstone = "Gemstone" // set once the player's gemstone was noticed
)

// The steps of varEx. An absent variable reads as exStart.
const (
	exIntroDone      = -5 // the first page is followed up; no reminder is due
	exPageClosed     = -4 // the first page was closed; a reminder is due
	exSecondVoiceDue = -3 // the first page was shown; its second voice is due
	exFirstPageDue   = -2 // just entered the world; the first page is due
	exStart          = 0  // the helper's steps have not moved yet
	exHunting        = 1  // sent to hunt
	exGremlinSlain   = 2  // a gremlin died; the gemstone may drop
	exGemstoneTraded = 3  // the helper took the gemstone
	exGuideSent      = 4  // sent to the newbie guide, or paid by it
)
