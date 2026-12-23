# 08.07 — Panic, recover and when to use them

Use ordinary errors for expected failures. Recover only at an appropriate boundary in the same goroutine; do not silently swallow unexpected panics.

Run: `go run .`

Test: `go test -v`

Reconstructed supplementary reference code.
