package main

import "testing"
func TestTag(t *testing.T){if v,ok:=jsonTag(&Employee{},"Name");v!="name"||!ok{t.Fatal(v,ok)};if _,ok:=jsonTag(42,"Name");ok{t.Fatal("expected no tag")};if _,ok:=jsonTag(nil,"Name");ok{t.Fatal("expected no tag")}}
