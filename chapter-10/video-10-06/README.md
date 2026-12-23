# 10.06 — Select statement and timeouts

Select waits on multiple operations. If several are ready, one is selected pseudo-randomly.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
