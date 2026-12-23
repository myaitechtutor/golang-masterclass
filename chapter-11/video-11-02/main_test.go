package main

import ("testing";"context")
func TestID(t *testing.T){ctx:=context.WithValue(context.Background(),requestKey{},"abc");if requestID(ctx)!="abc"||requestID(context.Background())!=""{t.Fatal("wrong ID")}}
