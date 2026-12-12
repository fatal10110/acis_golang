package xml

import (
	"fmt"
	"os"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// readTemplates decodes every ".xml" skill or item file directly under dir,
// reporting the names document does not have to o.
func readTemplates[T any](o options, dir, kind string, document shape) ([]xmlread.Document[T], error) {
	return xmlread.ReadDir[T](dir, kind, func(path string, dst any) error {
		data, err := readTemplateXML(path, dst)
		if err != nil || !o.scansNames() {
			return err
		}
		return o.scan(path, data, document.child)
	})
}

// readTemplateXML reads a skill or item file and returns its bytes: the
// decoder it uses brackets each CDATA section with cdataBound tokens (see
// cdataMarker).
func readTemplateXML(path string, dst any) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("xml: read %s: %w", path, err)
	}
	if err := newTemplateDecoder(data).Decode(dst); err != nil {
		return nil, fmt.Errorf("xml: parse %s: %w", path, err)
	}
	return data, nil
}
