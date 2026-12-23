package main

import "fmt"
func exchange(n int)int{ch:=make(chan int);go func(){ch<-n*2}();return <-ch}
func main(){fmt.Println(exchange(21))}
