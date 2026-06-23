package gen

// PaginationLimit and PaginationOffset back the `x-go-type` references in the
// vendored spec's pagination query parameters (the Limit/Offset components).
//
// The platform defines these in a hand-written companion file alongside its own
// generated code; the SDK mirrors that pattern here so the generated package is
// self-contained. They are only referenced by the inbox/list parameters, which
// the SDK facade does not currently expose. This file is hand-written and is
// not overwritten by `go generate`.
type (
	PaginationLimit  int
	PaginationOffset int
)
