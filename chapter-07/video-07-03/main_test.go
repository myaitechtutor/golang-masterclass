package main

import "testing"

func TestTypedNil(t *testing.T) {
	if bad() == nil || good() != nil {
		t.Fatal("unexpected interface nil comparison")
	}
}
