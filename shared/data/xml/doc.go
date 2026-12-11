// Package xml loads the datapack's XML tables into the types of
// shared/model, so a server and a client read the same files with the same
// code.
//
// Each Load function reads one table and loads nothing else. A table that
// refers to another takes it as an argument, and nil skips what needs it.
//
// The loaders do not log. A file that cannot be read, or a row a loader
// cannot build, fails the load with an error naming the file. What a loader
// passed over without failing is reported to the function given with
// OnProblem.
package xml
