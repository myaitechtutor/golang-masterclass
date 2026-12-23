# 09.05 — Work stealing and processor handoff

This sequential model illustrates stealing roughly half a queue, not the actual runtime algorithm. A P may be reassigned when an M blocks in a syscall.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
