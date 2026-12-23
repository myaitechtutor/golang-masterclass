package main

import "testing"
func TestFirst(t *testing.T){if v,ok:=First([]int{42});v!=42||!ok{t.Fatal(v,ok)};if _,ok:=First([]string{});ok{t.Fatal("expected empty")}}
