// Package conformance is the tests of package telemetry: they hold what it
// sends, and what it reads of an answer, to OpenTelemetry's own generated
// types.
//
// It is a module of its own, so that the library's go.mod requires nothing
// that only judges it. Its go.mod does not require the library: the two
// build as one workspace, which `just test` makes, and `go test ./...` at
// the root does not come here.
package conformance
