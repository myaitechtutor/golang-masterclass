package main

import "testing"
func TestSquares(t *testing.T){a:=squares(5);if len(a)!=5{t.Fatal(a)};for i,v:=range a{if v!=i*i{t.Fatal(a)}}}
