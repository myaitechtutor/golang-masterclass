package main

import "testing"
func TestParseID(t *testing.T){if v,e:=parseID(" 42 ");v!=42||e!=nil{t.Fatal(v,e)};if _,e:=parseID("abc");e==nil{t.Fatal("expected error")}}
