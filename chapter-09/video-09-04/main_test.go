package main

import "testing"
func TestQueues(t *testing.T){q:=Queues{Local:[]int{1},Global:[]int{2}};for _,want:=range []int{1,2}{v,ok:=q.Next();if !ok||v!=want{t.Fatal(v,ok)}};if _,ok:=q.Next();ok{t.Fatal("not empty")}}
