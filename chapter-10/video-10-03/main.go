package main

import "fmt"
func batch()[]int{ch:=make(chan int,3);for i:=1;i<=3;i++{ch<-i};close(ch);var out []int;for v:=range ch{out=append(out,v)};return out}
func main(){fmt.Println(batch())}
