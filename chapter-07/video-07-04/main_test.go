package main

import "testing"

func TestDescribe(t *testing.T) {
	for _, c := range []struct {
		v    any
		want string
	}{{42, "int: 42"}, {"Go", "string: Go"}, {nil, "nil"}, {true, "other"}} {
		if got := describe(c.v); got != c.want {
			t.Fatal(got)
		}
	}
}
