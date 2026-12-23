# 09.07 — GOMAXPROCS and scheduler tracing

GOMAXPROCS controls simultaneous Go execution capacity, not total goroutines or OS threads. Run GODEBUG=schedtrace=100,scheddetail=1 go run . to inspect scheduler diagnostics. Short programs may finish before periodic output.

Run: `go run .`

Test: `go test -race -v`

Reconstructed supplementary reference code.
