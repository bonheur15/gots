# Dependency policy

`gots` has no third-party production dependencies. The dependency gate runs
`go list -deps -json ./...` and rejects imports outside the Go standard library
and the `gots` module. Official specifications and pinned conformance fixtures
are reference data, not runtime dependencies.
