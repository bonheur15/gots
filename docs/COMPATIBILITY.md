# Compatibility policy

The compatibility target is versioned and evidence-based. A feature is marked
implemented only when its scanner/parser, diagnostics, VM behavior, generated-Go
behavior, and regression tests agree. The current repository is a foundation
milestone and does not claim ECMAScript or TypeScript conformance yet.

The authoritative status lives in `specs/ecma262-2026.yaml`,
`specs/typescript-6.yaml`, and `specs/exclusions.yaml`. Unsupported syntax must
produce a stable diagnostic code and must never be silently accepted.

The detailed implementation backlog and Phase 1 exit criteria are maintained
in `docs/ROADMAP.md`. Passing a local smoke test does not promote a feature to
the compatibility claim; the traceability manifests and official corpus gate
remain authoritative.

Phase 1 currently provides a source-spanned AST for the implemented statement
and expression subset, JavaScript/TypeScript/TSX parser modes, recovery
diagnostics, and lexical binding checks. The conformance corpus hook is present
under `test/conformance`; synchronized official fixtures remain a release gate.
