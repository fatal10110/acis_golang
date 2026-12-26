package npc

import "strings"

// VillageMaster reports whether f is a village master of any kind.
func (f *Folk) VillageMaster() bool {
	return strings.HasPrefix(hostileKind(f.Instance).String(), "VillageMaster")
}
