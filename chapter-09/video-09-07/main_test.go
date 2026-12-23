package main

import ("testing";"runtime")
func TestLimit(t *testing.T){old:=runtime.GOMAXPROCS(0);if runWithLimit(2)!=2||runtime.GOMAXPROCS(0)!=old{t.Fatal("limit not restored")}}
