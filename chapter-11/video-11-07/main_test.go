package main

import "testing"
func TestBounded(t *testing.T){if bounded(20,3)!=20||bounded(0,1)!=0{t.Fatal("missing jobs")}}
