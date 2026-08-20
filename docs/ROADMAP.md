# gots implementation roadmap

This is the execution plan for the scoped ECMAScript 2026 and TypeScript
runtime. A feature is complete only when scanner rules, AST invariants, early
errors, binding, VM semantics, AOT behavior, diagnostics, source maps,
documentation, and conformance tests agree.

## Current status

The repository is at the Phase 1 parser/binder foundation milestone.

Implemented: source-spanned ASTs; UTF-8-aware scanning; comments, hashbangs,
strings, templates, numeric forms, Unicode identifiers, regex/division
heuristics, modern operators, JSX delimiters; JavaScript/TypeScript/TSX parser
modes; recovery diagnostics; blocks, variables, conditionals, loops, switch,
try/catch, functions, classes, modules, labels, throws, enums, namespaces,
decorator wrappers, arrays, objects, destructuring declarations, arrows,
constructors, updates, assertions, JSX children/fragments, and regex literals;
scope/binding/capture analysis; checked-in parser cases; and scanner/parser
fuzz targets.

Not complete: the AST is not yet the execution input (the VM compiler remains
a narrow legacy slice); class members/private names, complete assignment
targets and destructuring assignment, all grammar parameters, complete
TypeScript transforms, decorator semantics/metadata, full regex grammar,
official corpus synchronization, and exhaustive early errors are still open.

## Workstreams

### Frontend correctness

1. Finish punctuators and scanner state: compound assignment, shifts,
   exponentiation, private identifiers, optional chaining, nullish assignment,
   template substitutions, Unicode escapes, line terminators, JSX modes, and
   ASI boundaries.
2. Finish grammar productions: class elements, methods, private fields,
   destructuring assignment, import/export forms and attributes, `for await`,
   grammar-parameter interactions, and all expression precedence.
3. Keep Script, Module, TypeScript, and TSX source goals distinct; diagnostics
   must identify recovery versus accepted syntax.

Gate: every manifest production has a test, accepted ASTs validate, and
malformed input never panics, hangs, or produces out-of-range spans.

### Binding and early errors

1. Separate value, type, namespace, private-name, and import/export symbols.
2. Implement hoisting, TDZ, `var`/lexical restrictions, duplicate parameters,
   strict-mode restrictions, catch bindings, label targets, private-brand
   checks, export conflicts, and assignment-target validation.
3. Track captures and environments for functions, arrows, generators, async
   functions, class static blocks, and namespaces.

Gate: strict/sloppy Script, Module, TS, and TSX early-error cases pass with
stable diagnostic codes and clause references.

### TypeScript and TSX

1. Parse and erase all type-only syntax without changing runtime side effects:
   mapped/conditional/infer types, overloads, `declare`, type imports/exports,
   generic calls, and namespace/declaration merging.
2. Implement runtime transforms for enums, namespaces, parameter properties,
   class-field options, standard and legacy decorators, metadata, and JSX
   classic/automatic/development/factory modes.
3. Pin syntax and emit baselines to TypeScript 6.0.3; categorize checker-only
   and declaration-only tests explicitly.

Gate: applicable TypeScript parser/emitter baselines pass with no silent skips.

### Conformance infrastructure

1. Add a stdlib-only synchronization tool that downloads pinned Test262 and
   TypeScript archives, verifies SHA-256 hashes, preserves licenses, and emits
   revision/feature manifests.
2. Implement Test262 interpretation for parse, module-resolution, runtime,
   strict/sloppy, async, agent, negative, and feature-flag cases.
3. Add sharded local/CI/nightly/release runners and commit minimized failures
   as regression seeds.

Gate: synchronized fixtures run reproducibly offline and report pass, fail,
skip, and unsupported-profile counts separately.

### Semantic integration

1. Lower validated AST into HIR Reference/Completion operations and MIR blocks
   with effects, exception edges, phi values, and source spans.
2. Replace the legacy bytecode compiler with MIR input; add closures,
   environments, calls, generators, async state machines, and abrupt
   completion propagation.
3. Feed the same MIR to VM and AOT and compare observable results.

Gate: no parser feature is execution-claimed without VM/AOT parity tests.

### Hardening

Add golden diagnostics, source-map tests, binder/regex/module/bytecode/MIR/VM
fuzz targets, cancellation/depth/size limits, race tests, deterministic-build
tests, and compatibility-manifest updates in the same change as each feature.

## Immediate backlog

1. Complete compound/optional/chained operators and assignment targets.
2. Parse class members, private names, static blocks, and method decorators.
3. Implement destructuring assignment and rest/default patterns.
4. Replace regex heuristics with scanner lexical state and a dedicated regex
   parser.
5. Build pinned-corpus synchronization and Test262 interpretation.
6. Start AST-to-HIR lowering only after frontend gates are green.

## Phase 1 definition of done

- Every in-scope scanner/parser production has a traceability entry and test.
- Script, Module, TypeScript, and TSX source goals are correct.
- Early errors and recovery diagnostics are stable and bounded.
- Binding, captures, namespaces, labels, and private names are validated.
- Official corpus synchronization and interpretation are reproducible.
- Release-budget fuzzing is clean with no hidden skips or unsupported claims.

Until these gates pass, status remains a foundation/parser milestone rather than
an ECMAScript or TypeScript compatibility claim.
