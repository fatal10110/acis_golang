package npcs

import "testing"

// emptyPrefixPage's one link has nothing before its '$': the whole command
// would come from the edit box.
const emptyPrefixPage = `<html><body><edit var="c"><a action="bypass -h $c">Go</a>` +
	`<a action="bypass $c">Go</a></body></html>`

// TestBypassEmptyPrefixLinkIsDropped pins a parity exception (#4976): a
// link with nothing before its '$' admits no command, so a dialog command
// the page does not list is dropped with nothing sent. The reference keeps
// the empty prefix, which admits every command. With a page whose link
// carries a prefix, the same command opens its chat page.
func TestBypassEmptyPrefixLinkIsDropped(t *testing.T) {
	t.Parallel()
	w := bootFolkWorld(t, dialogPages(), noBypassReuse)
	f := w.spawnFolk(t, folkTemplate("Merchant", merchantID), 50)
	drainUntilQuiet(t, w.c)

	w.srv.ShowDialogPage(t, w.player, emptyPrefixPage)
	drainFrames(t, w.c)
	assertAnswer(t, w.bypass(t, npcCommand(f, "Chat 1")), nil, f, "")
	assertAnswer(t, w.bypass(t, "Quest Q001_LettersOfLove"), nil, f, "")

	w.openAnyNpcPage(t)
	assertAnswer(t, w.bypass(t, npcCommand(f, "Chat 1")), chatWindowAnswer, f, wantChatPage(dialogPage1, f))
}
