package xml

import (
	"encoding/xml"
	"time"

	"github.com/fatal10110/acis_golang/shared/data/xmlread"
)

// The attribute and file readers live in shared/data/xmlread, which the
// shared loaders use too. The loaders here reach them under these names.

type (
	coord              = xmlread.Coord
	coord32            = xmlread.Coord32
	intListAttr        = xmlread.IntList
	locationElement    = xmlread.Location
	attrsElement       = xmlread.Element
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

// loadTemplateDocuments is loadXMLDocuments for skill and item files, whose
// readers tell a CDATA section from the text around it (see readTemplateXML).
func loadTemplateDocuments[T any](dir, kind string) ([]xmlDocument[T], error) {
	return xmlread.ReadDir[T](dir, kind, readTemplateXML)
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

func (a *attrValues) fail(err error)      { a.Fail(err) }
func (a *attrValues) has(key string) bool { return a.Has(key) }

func (a *attrValues) str(key string) string             { return a.Str(key) }
func (a *attrValues) strDefault(key, def string) string { return a.StrDefault(key, def) }
func (a *attrValues) strArray(key string) []string      { return a.StrArray(key) }

func (a *attrValues) boolean(key string) bool               { return a.Bool(key) }
func (a *attrValues) boolDefault(key string, def bool) bool { return a.BoolDefault(key, def) }

func (a *attrValues) int(key string) int                       { return a.Int(key) }
func (a *attrValues) intDefault(key string, def int) int       { return a.IntDefault(key, def) }
func (a *attrValues) int32(key string) int32                   { return a.Int32(key) }
func (a *attrValues) int32Default(key string, def int32) int32 { return a.Int32Default(key, def) }
func (a *attrValues) int64(key string) int64                   { return a.Int64(key) }
func (a *attrValues) int64Default(key string, def int64) int64 { return a.Int64Default(key, def) }
func (a *attrValues) int32Literal(key string) int32            { return a.Int32Literal(key) }
func (a *attrValues) int32LiteralDefault(key string, def int32) int32 {
	return a.Int32LiteralDefault(key, def)
}

func (a *attrValues) float32Default(key string, def float32) float32 {
	return a.Float32Default(key, def)
}
func (a *attrValues) float64(key string) float64 { return a.Float64(key) }
func (a *attrValues) float64Default(key string, def float64) float64 {
	return a.Float64Default(key, def)
}

func (a *attrValues) intArray(key string) []int         { return a.IntArray(key) }
func (a *attrValues) float64Array(key string) []float64 { return a.Float64Array(key) }

func (a *attrValues) gameDuration(key string) time.Duration { return a.GameDuration(key) }

func attrEnum[E any](a *attrValues, key string, parse func(string) (E, error)) E {
	return xmlread.Enum(a.Values, key, parse)
}

func attrEnumDefault[E any](a *attrValues, key string, parse func(string) (E, error), def E) E {
	return xmlread.EnumDefault(a.Values, key, parse, def)
}
