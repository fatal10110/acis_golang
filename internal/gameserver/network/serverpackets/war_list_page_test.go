package serverpackets

import (
	"math"
	"slices"
	"strconv"
	"testing"
)

// TestWarListPage covers the page numbers the reference packets do not: the
// client chooses the page, so negative and huge ones arrive too.
func TestWarListPage(t *testing.T) {
	names := make([]string, 30)
	for i := range names {
		names[i] = strconv.Itoa(i)
	}
	for _, tc := range []struct {
		tab, page int32
		want      []string
	}{
		{0, -2, names},
		{1, 0, names[:13]},
		{1, 1, names[13:26]},
		{1, 2, names[26:]},
		{1, 3, nil},
		{1, -1, nil},
		{1, -2, names},
		{1, math.MinInt32, names},
		{1, math.MaxInt32, nil},
	} {
		if got := warListPage(tc.tab, tc.page, names); !slices.Equal(got, tc.want) {
			t.Errorf("warListPage(%d, %d) = %v, want %v", tc.tab, tc.page, got, tc.want)
		}
	}
}
