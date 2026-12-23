package main

import "testing"
func TestBoundary(t *testing.T){if e:=boundary(func(){panic("broken")});e==nil{t.Fatal("expected recovered panic")};if e:=boundary(func(){});e!=nil{t.Fatal(e)}}
