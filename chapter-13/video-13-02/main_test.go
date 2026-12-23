package main

import ("testing";"context";"time")
func TestTicks(t *testing.T){ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel();if ticks(ctx,time.Millisecond,3)!=3{t.Fatal("wrong count")};if ticks(ctx,time.Millisecond,0)!=0{t.Fatal("expected zero")}}
