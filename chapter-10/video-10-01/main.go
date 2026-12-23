package main

import "fmt"
func message() string { ch:=make(chan string,1);ch<-"hello";return <-ch }
func main(){fmt.Println(message())}
