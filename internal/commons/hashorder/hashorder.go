// Package hashorder is shared/commons/hashorder under the server's import
// path.
package hashorder

import "github.com/fatal10110/acis_golang/shared/commons/hashorder"

// Set is hashorder.Set.
type Set = hashorder.Set

// MapIndex is hashorder.MapIndex.
func MapIndex(id int32, count int) int { return hashorder.MapIndex(id, count) }

// TextHash is hashorder.TextHash.
func TextHash(s string) int32 { return hashorder.TextHash(s) }

// SortMap is hashorder.SortMap.
func SortMap[K any](keys []K, hash func(K) int32) { hashorder.SortMap(keys, hash) }
