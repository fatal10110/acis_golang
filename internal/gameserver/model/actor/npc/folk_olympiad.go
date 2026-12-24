package npc

// OlympiadManager reports whether f is an Olympiad manager.
func (f *Folk) OlympiadManager() bool {
	return hostileKind(f.Instance) == KindOlympiadManagerNpc
}
