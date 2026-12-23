package main

import("fmt";"runtime";"sync")
func work(n int)int{var wg sync.WaitGroup;out:=make(chan int,n);for i:=0;i<n;i++{wg.Add(1);go func(){defer wg.Done();runtime.Gosched();out<-1}()};wg.Wait();close(out);total:=0;for v:=range out{total+=v};return total}
func main(){fmt.Println("P limit:",runtime.GOMAXPROCS(0));fmt.Println("completed:",work(10))}
