package main

import "testing"
func TestBatch(t *testing.T){v:=batch();if len(v)!=3||v[0]!=1||v[2]!=3{t.Fatal(v)}}
