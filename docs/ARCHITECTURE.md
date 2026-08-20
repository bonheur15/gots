# Architecture

The engine has one semantic pipeline and two backends:

source -> scanner -> AST -> binder/lowering -> semantic IR
                                             |-> register bytecode -> VM
                                             `-> Go source -> native binary

The initial implementation keeps the public `gots.Engine`, `Value`,
`Diagnostic`, and `Artifact` contracts stable while the internal AST, bytecode,
and runtime representations evolve. JavaScript abrupt completions are modeled
as explicit runtime results; Go panics are reserved for violated internal
invariants.

Every feature must eventually have VM tests, AOT parity tests, source mapping
tests, and conformance coverage before it is marked complete.
