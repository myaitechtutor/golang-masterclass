package main

import "testing"
func TestSquares(t *testing.T){a:=squares(5);for i,v:=range a{if v!=i*i{t.Fatal(a)}}}
