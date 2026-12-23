package main

import "testing"
func TestPool(t *testing.T){v:=pool([]int{1,2,3},2);if len(v)!=3||v[2]!=9||v[1]!=4{t.Fatal(v)}}
