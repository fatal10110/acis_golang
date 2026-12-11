package xmlread

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// ReadFile decodes the XML file at path into dst and returns the file's
// bytes.
func ReadFile(path string, dst any) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("xml: read %s: %w", path, err)
	}
	if err := xml.Unmarshal(data, dst); err != nil {
		return nil, fmt.Errorf("xml: parse %s: %w", path, err)
	}
	return data, nil
}

// Document is one decoded file of a directory.
type Document[T any] struct {
	Path string
	Data T
}

// ReadDir decodes every ".xml" file directly under dir with read, in path
// order. A directory with none is an error. kind names the table in errors.
func ReadDir[T any](dir, kind string, read func(path string, dst any) error) ([]Document[T], error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.xml"))
	if err != nil {
		return nil, fmt.Errorf("xml: list %s files in %s: %w", kind, dir, err)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("xml: no %s files found in %s", kind, dir)
	}
	sort.Strings(paths)

	docs := make([]Document[T], 0, len(paths))
	for _, path := range paths {
		var doc T
		if err := read(path, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", kind, err)
		}
		docs = append(docs, Document[T]{Path: path, Data: doc})
	}
	return docs, nil
}

// BuildAll builds each element in els into a T via build, wrapping any error
// with path. It is the shared shape for a flat XML list: build reads the
// element's attributes through a Values (setting its Prefix to name the
// element) and returns the typed model value.
func BuildAll[T any](path string, els []Element, build func(*Values) (T, error)) ([]T, error) {
	out := make([]T, 0, len(els))
	for _, el := range els {
		v, err := build(NewValues(Fold(el.Attrs), ""))
		if err != nil {
			return nil, fmt.Errorf("xml: %s: %w", path, err)
		}
		out = append(out, v)
	}
	return out, nil
}
