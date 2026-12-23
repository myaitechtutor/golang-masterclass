# 11.05 — Pipeline pattern

Each stage owns its output channel. Drain all results; add cancellation if consumers may stop early.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
