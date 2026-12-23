package main

import "testing"
func TestPoint(t *testing.T){if localSum(2,3)!=5{t.Fatal("wrong sum")};p:=newPoint(2,3);if p.X!=2||p.Y!=3{t.Fatal(p)}}
