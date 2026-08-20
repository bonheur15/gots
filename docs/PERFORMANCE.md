# Performance testing

Benchmarks are deterministic and use the Go testing package. The benchmark
runner records Go version, OS, architecture, CPU count, optimization mode, and
input corpus. Performance changes require benchmark evidence and must not
disable semantic or parity tests.
