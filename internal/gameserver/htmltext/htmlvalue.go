// Package htmltext prepares text for a server HTML window: placeholder
// values, player text escaping, and the link-word strip that keeps player
// text from carrying a bypass link.
package htmltext

import "strings"

// Value returns value as an HTML window's placeholder substitution writes
// it into the page. The substitution reads a backslash as quoting the
// character after it, which it keeps alone, so "a\b" shows as "ab" and
// "a\\b" as "a\b". A backslash ending the value is kept, so the
// page is still sent. A backslash before a dollar sign quotes it like any
// other character, so "a\$1" shows as "a$1" and the page is still sent
// too (#4718).
func Value(value string) string {
	if !strings.Contains(value, `\`) {
		return value
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+1 < len(value) {
			i++
		}
		b.WriteByte(value[i])
	}
	return b.String()
}

// StripLinkWords takes the words "action" and "bypass" out of text a
// player wrote, so it carries no link once an HTML window shows it. It
// runs on the text as the window shows it, after Value has dropped the
// quoting backslashes, so "act\ion" cannot turn back into a link word, and
// it repeats until neither word is left, so "actactionion" cannot either.
func StripLinkWords(text string) string {
	for strings.Contains(text, "action") || strings.Contains(text, "bypass") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "action", ""), "bypass", "")
	}
	return text
}

// htmlTextEscaper turns the markup characters of player text into
// entities.
var htmlTextEscaper = strings.NewReplacer("<", "&lt;", ">", "&gt;", `"`, "&quot;")

// Escape returns text a player wrote as a server HTML page shows it: its <, >
// and " become entities, so it opens no tag, ends no attribute value and
// carries no link, whoever views the page.
func Escape(text string) string {
	return htmlTextEscaper.Replace(text)
}
