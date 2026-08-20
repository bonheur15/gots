# gots

`gots` is a from-scratch, standard-library-only Go implementation of a
JavaScript/TypeScript execution and compilation pipeline.

The repository currently contains the first vertical slice: source positions,
a handwritten scanner and expression parser, bytecode instructions, a small VM,
an embeddable engine API, and an offline generated-Go build path. The complete
ECMAScript and TypeScript compatibility target is tracked in the implementation
plan and will be delivered incrementally behind conformance gates.

The current slice supports primitive constants, variables, assignments,
arithmetic, comparisons, booleans, null, unary operators, comments, `if`/`else`,
`while`, string addition, and `console.log`. It is not yet an ECMAScript or
TypeScript-conformant runtime. Unsupported syntax is reported as a diagnostic;
no claim of full compatibility is made until the conformance phases are
implemented.

See [docs/ROADMAP.md](docs/ROADMAP.md) for the current implementation status,
missing work, improvement backlog, and Phase 1 completion gates.

Production code is restricted to the Go standard library and this module.
