# Contributing

Every change must remain standard-library-only in shipped Go code. A feature
change includes focused unit tests, at least one integration or golden test,
and VM/AOT parity coverage once both backends support the feature.

Run `make check` before submitting. Do not edit generated files manually; update
the generator and regenerate them. Specification-sensitive code includes a
clause reference and an entry in the traceability manifest.
