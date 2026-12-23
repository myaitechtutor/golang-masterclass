package main

import "fmt"
func send(ch chan<- int,v int){ch<-v}
func receive(ch <-chan int)int{return <-ch}
func choose()int{var disabled <-chan int;ready:=make(chan int,1);send(ready,42);select{case v:=<-disabled:return v;case v:=<-ready:return v}}
func main(){fmt.Println(choose());ch:=make(chan int,1);send(ch,7);fmt.Println(receive(ch))}
