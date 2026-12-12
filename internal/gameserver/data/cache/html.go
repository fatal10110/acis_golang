package cache

import (
	"io/fs"

	sharedxml "github.com/fatal10110/acis_golang/shared/data/xml"
)

// HTML is sharedxml.HTML, the datapack HTML pages.
type HTML = sharedxml.HTML

// LoadHTML is sharedxml.LoadHTML.
func LoadHTML(dir string) (h *HTML, undecodable []string, err error) {
	return sharedxml.LoadHTML(dir)
}

// LoadHTMLFS is sharedxml.LoadHTMLFS.
func LoadHTMLFS(fsys fs.FS) (h *HTML, undecodable []string, err error) {
	return sharedxml.LoadHTMLFS(fsys)
}
