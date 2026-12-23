package main

import ("testing";"context")
func TestWait(t *testing.T){ctx,cancel:=context.WithCancel(context.Background());cancel();if wait(ctx)!=context.Canceled{t.Fatal("expected cancellation")}}
