package gameservertest

// WithLinkObjectIDs makes wrap(next) the object id allocator of the client
// link and the player services, where next is the server's own; a suite runs
// the factory dry for one request or counts the ids a request takes. Without
// it they allocate from next.
func WithLinkObjectIDs(wrap func(next func() (int32, error)) func() (int32, error)) Option {
	return func(o *options) { o.linkIDs = wrap }
}

// idFunc is an object id allocator made of a function.
type idFunc func() (int32, error)

func (f idFunc) NextID() (int32, error) { return f() }
