package main

import("fmt";"sync")
func fanIn(inputs ...<-chan int)<-chan int{out:=make(chan int);var wg sync.WaitGroup;for _,in:=range inputs{wg.Add(1);go func(c <-chan int){defer wg.Done();for v:=range c{out<-v}}(in)};go func(){wg.Wait();close(out)}();return out}
func run()int{jobs:=make(chan int,4);for i:=1;i<=4;i++{jobs<-i};close(jobs);worker:=func()<-chan int{out:=make(chan int);go func(){defer close(out);for v:=range jobs{out<-v*v}}();return out};sum:=0;for v:=range fanIn(worker(),worker()){sum+=v};return sum}
func main(){fmt.Println(run())}
