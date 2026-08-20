# Diagnostics

Diagnostics have stable `GOTS` codes, severity, source file, one-based line and
column, optional end position, and optional notes. Text output is intended for
humans; JSON output is intended for editors and automation. User source errors
are recoverable diagnostics, never Go panics.
