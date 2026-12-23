package main

import "testing"
func TestDivide(t *testing.T){if v,e:=divide(10,2);v!=5||e!=nil{t.Fatal(v,e)};if _,e:=divide(10,0);e==nil{t.Fatal("expected error")}}
