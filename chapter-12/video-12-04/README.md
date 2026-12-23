# 12.04 — Stack vs heap memory

Goroutine stacks grow as needed; heap objects are managed by the garbage collector. Returning a pointer is safe in Go. Actual placement depends on compiler escape analysis and optimization, not syntax alone.

Run: `go run .`

Test: `go test -v`

Reconstructed supplementary reference code.
