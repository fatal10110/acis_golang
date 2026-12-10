// Package shared is the root of a module that the servers and clients
// outside this repository both import: the wire encoding, the login, link
// and game ciphers, and the geodata region format.
//
// It never imports a server package. Its exported names and their behavior
// are a public API: changing one is a new version for a consumer.
package shared
