# Security boundary

The host API is permission-gated to prevent accidental filesystem, environment,
and network access. This is a trusted-code boundary, not a hostile-code
sandbox. Untrusted programs must run in an OS-level sandbox outside the gots
process. Context cancellation and step limits are correctness and operational
controls, not isolation guarantees.
