# 10.04 — Closing channels and range

The producer owns closure; range drains values until closed. Sending to a closed channel panics.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
