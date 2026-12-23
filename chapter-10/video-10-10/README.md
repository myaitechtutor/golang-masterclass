# 10.10 — Deadlocks and the race detector

Receive before waiting for a sender on an unbuffered channel. Reversing these operations would deadlock. The race detector finds observed data races, not all deadlocks.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
