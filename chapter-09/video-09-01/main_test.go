package main

import "testing"
func TestSum(t *testing.T){if sumParallel([]int{1,2},[]int{3,4})!=10{t.Fatal("wrong sum")}}
