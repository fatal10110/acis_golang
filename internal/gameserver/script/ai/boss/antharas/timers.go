package antharas

// Timer names started and handled here.
const (
	moveInTimer        = "1001" // sends the woken boss to its stage
	idleTimer          = "1002" // resets a fight no one has hit in for too long
	entry1Timer        = "1201" // entry scene, first camera shot
	entry2Timer        = "1202" // second shot
	entry3Timer        = "1203" // third shot
	entry4Timer        = "1204" // fourth shot
	entry5Timer        = "1205" // last shot, then the fight
	behemothTimer      = "2001" // calls the Behemoth Dragon
	behemothResetTimer = "2002" // lets it call another
	wakeTimer          = "3001" // the Heart of Warding wakes him once the wait ends
)
