# Conformance fixtures

This directory is the local runner boundary for pinned ECMAScript parser cases
and TypeScript syntax cases. The runner will consume version-pinned Test262 and
TypeScript fixtures when those corpora are synchronized; no network or external
package is required by production builds. Until synchronization is enabled, the
parser package tests provide the checked-in smoke and malformed-input corpus.
This is not a substitute for the official suites. Synchronized fixtures must
record their upstream revision, license files, hash, feature metadata, and
expected-negative interpretation. See `docs/ROADMAP.md` for the synchronization
and runner exit gate.
