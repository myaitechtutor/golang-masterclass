package main

import ("testing"; "errors")
func TestWrapping(t *testing.T){if !errors.Is(wrapped(),ErrMissing)||errors.Is(formatted(),ErrMissing){t.Fatal("unexpected wrapping behavior")}}
