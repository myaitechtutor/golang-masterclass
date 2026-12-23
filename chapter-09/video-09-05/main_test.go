package main

import "testing"
func TestSteal(t *testing.T){q:=[]int{1,2,3,4};s:=steal(&q);if len(q)!=2||len(s)!=2||s[0]!=3{t.Fatal(q,s)}}
