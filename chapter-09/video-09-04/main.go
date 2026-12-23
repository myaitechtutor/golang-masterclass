package main

import("fmt";"sync")
type Queues struct{Local,Global []int}
func(q *Queues)Next()(int,bool){if len(q.Local)>0{v:=q.Local[0];q.Local=q.Local[1:];return v,true};if len(q.Global)>0{v:=q.Global[0];q.Global=q.Global[1:];return v,true};return 0,false}
func main(){q:=Queues{Local:[]int{1,2},Global:[]int{3}};var wg sync.WaitGroup;wg.Add(1);go func(){defer wg.Done();for{v,ok:=q.Next();if !ok{return};fmt.Println(v)}}();wg.Wait()}
