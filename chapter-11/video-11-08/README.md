# 11.08 — Goroutine leaks and graceful cancellation

Cancellation must be selectable even while a producer is blocked sending. Wait for shutdown explicitly.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
