package main

import "fmt"
func produce(n int)<-chan int{ch:=make(chan int);go func(){defer close(ch);for i:=1;i<=n;i++{ch<-i}}();return ch}
func total(n int)int{s:=0;for v:=range produce(n){s+=v};return s}
func main(){fmt.Println(total(5))}
