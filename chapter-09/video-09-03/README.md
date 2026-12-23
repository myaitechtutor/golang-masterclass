# 09.03 — Go scheduler — G-M-P model

G is a goroutine, M an OS thread, P a scheduler execution resource. Gosched yields execution; this example does not expose internal scheduler state.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
