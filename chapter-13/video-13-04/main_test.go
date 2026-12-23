package main

import ("testing";"strings")
func TestCopy(t *testing.T){var b strings.Builder;if e:=copyLines(strings.NewReader("go\n"),&b);e!=nil||b.String()!="GO\n"{t.Fatal(b.String(),e)}}
