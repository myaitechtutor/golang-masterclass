package main

import ("testing";"context")
func TestRun(t *testing.T){if e:=run(context.Background(),true);e==nil||e.Error()!="job failed"{t.Fatal(e)};if e:=run(context.Background(),false);e!=nil{t.Fatal(e)}}
