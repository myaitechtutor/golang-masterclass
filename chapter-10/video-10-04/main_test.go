package main

import "testing"
func TestTotal(t *testing.T){if total(5)!=15||total(0)!=0{t.Fatal("wrong sum")};ch:=produce(0);if _,ok:=<-ch;ok{t.Fatal("expected closed channel")}}
