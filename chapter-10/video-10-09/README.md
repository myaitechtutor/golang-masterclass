# 10.09 — Atomic operations and race conditions

Atomic operations protect individual values, not arbitrary multi-step invariants. Use a mutex for compound state.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
