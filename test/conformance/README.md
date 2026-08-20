# Conformance fixtures

This directory is the local runner boundary for pinned ECMAScript parser cases
and TypeScript syntax cases. The runner will consume version-pinned Test262 and
TypeScript fixtures when those corpora are synchronized; no network or external
package is required by production builds. Until synchronization is enabled, the
parser package tests provide the checked-in smoke and malformed-input corpus.
