package xml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"slices"
	"strings"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// shape is what a loader reads of one element: its attributes and its child
// elements, both by local name. Names match exactly, as the decoder matches
// them, unless foldTags says otherwise.
type shape struct {
	attrs    []string
	children map[string]shape
	// foldTags matches child tags ignoring case, as the item and skill
	// decoders do. Attribute names still match exactly.
	foldTags bool
	// anyChild marks an element whose children the loader takes whatever
	// their names: nothing inside them is checked.
	anyChild bool
}

// child is what is read of the child element tag, if it is one s lists.
func (s shape) child(tag string) (shape, bool) {
	if !s.foldTags {
		child, ok := s.children[tag]
		return child, ok
	}
	for name, child := range s.children {
		if strings.EqualFold(name, tag) {
			return child, true
		}
	}
	return shape{}, false
}

// xsiSpace is the namespace of the schema location attributes a file may
// carry on its root.
const xsiSpace = "http://www.w3.org/2001/XMLSchema-instance"

// read decodes the file at path into dst and, when the caller asked for
// problems, reports every name in it that root does not have.
func (o options) read(path string, dst any, root shape) error {
	data, err := xmlread.ReadFile(path, dst)
	if err != nil || !o.scansNames() {
		return err
	}
	// The root's own tag is not checked: no loader that reads this way
	// reads it.
	return o.scan(path, data, func(string) (shape, bool) { return root, true })
}

// scan reports every unknown name in data, the contents of the file at path.
// rootShape gives what is read of the root element from its tag; a root it
// does not know is itself reported.
func (o options) scan(path string, data []byte, rootShape func(tag string) (shape, bool)) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := d.Token()
		if err != nil {
			return fmt.Errorf("xml: parse %s: %w", path, err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		root, ok := rootShape(start.Name.Local)
		if !ok {
			line, _ := d.InputPos()
			o.report(Problem{Kind: UnknownElement, File: path, Line: line, Element: start.Name.Local})
			return nil
		}
		if err := o.check(d, path, start.Name.Local, start, root); err != nil {
			return fmt.Errorf("xml: parse %s: %w", path, err)
		}
		return nil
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
			if s.anyChild {
				if err := d.Skip(); err != nil {
					return err
				}
				continue
			}
			path := element + "/" + t.Name.Local
			child, ok := s.child(t.Name.Local)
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
