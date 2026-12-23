package main

import "testing"
func TestChoose(t *testing.T){if choose()!=42{t.Fatal("wrong channel")};ch:=make(chan int,1);send(ch,7);if receive(ch)!=7{t.Fatal("wrong value")}}
