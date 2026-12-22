package xml

import "fmt"

// Option adjusts how one Load call reads its files.
type Option func(*options)

type options struct {
	report   func(Problem)
	rowsOnly bool
}

// scansNames reports whether the files are to be read a second time for the
// names the loader does not know.
func (o options) scansNames() bool { return o.report != nil && !o.rowsOnly }

// problem reports p to the function OnProblem was given, if any.
func (o options) problem(p Problem) {
	if o.report != nil {
		o.report(p)
	}
}

func newOptions(opts []Option) options {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// OnProblem has a Load call report every Problem it finds to report, on the
// calling goroutine, before it returns. A load that fails may have reported
// some already. Without this option the loader does not look for names it
// does not know.
func OnProblem(report func(Problem)) Option {
	return func(o *options) { o.report = report }
}

// WithoutUnknownNames keeps OnProblem to rejected rows and unresolved
// values. Finding unknown names takes a second pass over every file, which a
// caller that would discard them need not pay for.
func WithoutUnknownNames() Option {
	return func(o *options) { o.rowsOnly = true }
}

// ProblemKind says what a Problem is.
type ProblemKind int

const (
	// UnknownElement is an element the loader reads nothing from. Nothing
	// inside it is reported.
	UnknownElement ProblemKind = iota + 1
	// UnknownAttribute is an attribute the loader does not read.
	UnknownAttribute
	// RejectedRow is a row the loader left out of its table and loaded the
	// rest without. A loader whose bad rows fail the whole load returns an
	// error instead.
	RejectedRow
	// UnresolvedValue is a value that names a table entry that is not
	// there. The loader read it as empty and kept the row it belongs to.
	UnresolvedValue
)

// String names the kind.
func (k ProblemKind) String() string {
	switch k {
	case UnknownElement:
		return "unknown element"
	case UnknownAttribute:
		return "unknown attribute"
	case RejectedRow:
		return "rejected row"
	case UnresolvedValue:
		return "unresolved value"
	}
	return fmt.Sprintf("ProblemKind(%d)", int(k))
}

// Problem is something in a data file that a loader did not take into its
// table and that did not fail the load.
type Problem struct {
	Kind ProblemKind
	// File is the path of the data file.
	File string
	// Line is the line the element's start tag ends on, counting from 1; 0
	// means the loader did not track it (RejectedRow and UnresolvedValue
	// problems of the item, skill, door, spawnlist, recipe and multisell
	// loaders).
	Line int
	// Element is the element's path from the root, as "list/buyList/product".
	Element string
	// Attr is the attribute's name, for UnknownAttribute.
	Attr string
	// Err says why a RejectedRow was left out or what an UnresolvedValue
	// could not be resolved to. A loader that has more to say about it than
	// the cause gives an error type of its own (see OutOfWorldDoorError).
	Err error
}

// String describes the problem with its file and line.
func (p Problem) String() string {
	s := fmt.Sprintf("%s:%d: %s: %s", p.File, p.Line, p.Kind, p.Element)
	if p.Attr != "" {
		s += " " + p.Attr
	}
	if p.Err != nil {
		s += ": " + p.Err.Error()
	}
	return s
}
