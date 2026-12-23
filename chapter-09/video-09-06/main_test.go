package main

import "testing"
func TestExchange(t *testing.T){s,e:=exchange();if e!=nil||s!="hello"{t.Fatal(s,e)}}
