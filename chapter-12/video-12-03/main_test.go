package main

import "testing"
func TestSet(t *testing.T){s:=make(Set[int]);s.Add(1);s.Add(1);if len(s)!=1||!s.Contains(1)||s.Contains(2){t.Fatal(s)}}
