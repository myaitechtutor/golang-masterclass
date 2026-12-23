package main

import "testing"
func TestEscape(t *testing.T){if local(41)!=42||*escaping(41)!=41{t.Fatal("wrong value")}}
func BenchmarkLocal(b *testing.B){for i:=0;i<b.N;i++{_ = local(i)}}
func BenchmarkEscape(b *testing.B){for i:=0;i<b.N;i++{retained=escaping(i)}}
