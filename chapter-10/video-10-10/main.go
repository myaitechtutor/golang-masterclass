package main

import("fmt";"sync")
func transfer(v int)int{ch:=make(chan int);var wg sync.WaitGroup;wg.Add(1);go func(){defer wg.Done();ch<-v}();result:=<-ch;wg.Wait();return result}
func main(){fmt.Println(transfer(42))}
