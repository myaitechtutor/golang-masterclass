package main

import "testing"
func TestSum(t *testing.T){if Sum([]Salary{100,200})!=300||Sum([]float64{1.5,2.5})!=4{t.Fatal("wrong sum")}}
