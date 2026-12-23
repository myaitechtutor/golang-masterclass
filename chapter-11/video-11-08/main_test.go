package main

import ("testing";"context";"time")
func TestCancel(t *testing.T){ctx,cancel:=context.WithCancel(context.Background());defer cancel();out,done:=stream(ctx);if <-out!=0{t.Fatal("wrong value")};cancel();select{case <-done:case <-time.After(time.Second):t.Fatal("worker did not exit")}}
