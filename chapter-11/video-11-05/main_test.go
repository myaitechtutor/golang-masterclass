package main

import "testing"
func TestTotal(t *testing.T){if total(1,2,3)!=14||total()!=0{t.Fatal("wrong total")}}
