package main

import ("testing";"time")
func TestAwait(t *testing.T){ch:=make(chan int,1);ch<-42;if v,e:=await(ch,time.Second);v!=42||e!=nil{t.Fatal(v,e)};if _,e:=await(nil,time.Millisecond);e!=ErrTimeout{t.Fatal(e)};close(ch);if _,e:=await(ch,time.Second);e==nil{t.Fatal("expected closed error")}}
