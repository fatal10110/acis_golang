package xml

import (
	"encoding/xml"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// The attribute and file readers live in shared/data/xmlread, which the
// shared loaders use too. The loaders here reach them under these names.

type (
	coord              = xmlread.Coord
	coord32            = xmlread.Coord32
	intListAttr        = xmlread.IntList
	attrsElement       = xmlread.Element
	literal32          = xmlread.Literal32
	pointElement       = xmlread.PointElement
	xmlDocument[T any] = xmlread.Document[T]
)

func foldAttrs(attrs []xml.Attr) map[string]string { return xmlread.Fold(attrs) }

func readXML(path string, dst any) error {
	_, err := xmlread.ReadFile(path, dst)
	return err
}

func loadXMLDocuments[T any](dir, kind string) ([]xmlDocument[T], error) {
	return xmlread.ReadDir[T](dir, kind, readXML)
}

func buildAll[T any](path string, els []attrsElement, build func(*attrValues) (T, error)) ([]T, error) {
	return xmlread.BuildAll(path, els, func(v *xmlread.Values) (T, error) {
		return build(&attrValues{v})
	})
}

// attrValues is an xmlread.Values.
type attrValues struct{ *xmlread.Values }

func newAttrValues(vals map[string]string, prefix string) *attrValues {
	return &attrValues{xmlread.NewValues(vals, prefix)}
}

func (a *attrValues) fail(err error) { a.Fail(err) }

func (a *attrValues) str(key string) string             { return a.Str(key) }
func (a *attrValues) strDefault(key, def string) string { return a.StrDefault(key, def) }

func (a *attrValues) boolDefault(key string, def bool) bool { return a.BoolDefault(key, def) }

func (a *attrValues) int(key string) int                 { return a.Int(key) }
func (a *attrValues) intDefault(key string, def int) int { return a.IntDefault(key, def) }
func (a *attrValues) int32Literal(key string) int32      { return a.Int32Literal(key) }
