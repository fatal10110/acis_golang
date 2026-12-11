// Package xmlread holds the readers the datapack loaders are written with:
// the attribute parse modes, the attribute types a decoded element declares,
// the sticky-error Values bag over an element's attributes, and the file
// reading around them.
//
// Every loader reads through these, so a malformed value is accepted or
// rejected the same way in every table.
package xmlread
