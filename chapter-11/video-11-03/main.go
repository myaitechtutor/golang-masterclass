package main

import("fmt";"sync")
func pool(values []int,workers int)[]int{if workers<1{workers=1};jobs:=make(chan int);out:=make([]int,len(values));var wg sync.WaitGroup;for i:=0;i<workers;i++{wg.Add(1);go func(){defer wg.Done();for j:=range jobs{out[j]=values[j]*values[j]}}()};for i:=range values{jobs<-i};close(jobs);wg.Wait();return out}
func main(){fmt.Println(pool([]int{1,2,3},2))}
