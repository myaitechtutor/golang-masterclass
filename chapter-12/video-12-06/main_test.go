package main

import ("testing";"runtime")
func TestAllocate(t *testing.T){v:=allocate(3);if len(v)!=3||len(v[0])!=1024||v[0][0]!=1{t.Fatal("unexpected allocation")}}
func BenchmarkAllocate(b *testing.B){for i:=0;i<b.N;i++{v:=allocate(10);runtime.KeepAlive(v)}}
