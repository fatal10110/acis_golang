package xml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"slices"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// shape is what a loader reads of one element: its attributes and its child
// elements, both by local name. Names match exactly, as the decoder matches
// them.
type shape struct {
	attrs    []string
	children map[string]shape
}

// xsiSpace is the namespace of the schema location attributes a file may
// carry on its root.
const xsiSpace = "http://www.w3.org/2001/XMLSchema-instance"

// read decodes the file at path into dst and, when the caller asked for
// problems, reports every name in it that root does not have.
func (o options) read(path string, dst any, root shape) error {
	data, err := xmlread.ReadFile(path, dst)
	if err != nil || o.report == nil {
		return err
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := d.Token()
		if err != nil {
			return fmt.Errorf("xml: parse %s: %w", path, err)
		}
		// The root's own tag is not checked: no loader reads it.
		if start, ok := tok.(xml.StartElement); ok {
			if err := o.check(d, path, start.Name.Local, start, root); err != nil {
				return fmt.Errorf("xml: parse %s: %w", path, err)
			}
			return nil
		}
	}
}

// check reports the unknown names of the element start opened, at the path
// element, and consumes it.
func (o options) check(d *xml.Decoder, file, element string, start xml.StartElement, s shape) error {
	line, _ := d.InputPos()
	for _, a := range start.Attr {
		if a.Name.Space == "xmlns" || a.Name.Space == xsiSpace || (a.Name.Space == "" && a.Name.Local == "xmlns") {
			continue
		}
		if !slices.Contains(s.attrs, a.Name.Local) {
			o.report(Problem{Kind: UnknownAttribute, File: file, Line: line, Element: element, Attr: a.Name.Local})
		}
	}
	for {
		tok, err := d.Token()
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.EndElement:
			return nil
		case xml.StartElement:
			path := element + "/" + t.Name.Local
			child, ok := s.children[t.Name.Local]
			if !ok {
				line, _ := d.InputPos()
				o.report(Problem{Kind: UnknownElement, File: file, Line: line, Element: path})
				if err := d.Skip(); err != nil {
					return err
				}
				continue
			}
			if err := o.check(d, file, path, t, child); err != nil {
				return err
			}
		}
	}
}
