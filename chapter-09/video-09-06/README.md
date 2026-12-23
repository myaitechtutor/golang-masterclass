# 09.06 — Preemption and network polling

Network I/O can park a goroutine while other work runs. Runtime preemption is distinct from network polling; this loopback example demonstrates I/O, not direct observation of preemption. Test requires local TCP access.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
