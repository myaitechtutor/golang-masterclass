# 12.05 — Escape analysis

Inspect compiler diagnostics with go build -gcflags=-m . and compare allocations with go test -bench=. -benchmem. The noinline directives make this teaching example easier to inspect; exact diagnostics vary by compiler.

Run: `go run .`

Test: `go test -v`

Reconstructed supplementary reference code.
