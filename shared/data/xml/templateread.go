package xml

import (
	"fmt"
	"os"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// readTemplates decodes every ".xml" skill or item file directly under dir.
func readTemplates[T any](dir, kind string) ([]xmlread.Document[T], error) {
	return xmlread.ReadDir[T](dir, kind, readTemplateXML)
}

// readTemplateXML reads a skill or item file: the decoder it uses brackets
// each CDATA section with cdataBound tokens (see cdataMarker).
func readTemplateXML(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("xml: read %s: %w", path, err)
	}
	if err := newTemplateDecoder(data).Decode(dst); err != nil {
		return fmt.Errorf("xml: parse %s: %w", path, err)
	}
	return nil
}
