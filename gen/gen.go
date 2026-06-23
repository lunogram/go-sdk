// Package gen contains the low-level, spec-driven layer of the Lunogram Go SDK.
//
// The types in client.gen.go are generated from the vendored OpenAPI spec
// (../spec/client.yaml) with oapi-codegen. Do not edit them by hand; run
// `go generate ./...` (or `make generate`) to regenerate after the spec
// changes. See spec/SOURCE.md for the spec's source and pinned ref.
//
// The hand-written facade in the root package builds on these types; see the
// package documentation there for the public API.
package gen

//go:generate go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -config config.yaml ../spec/client.yaml
