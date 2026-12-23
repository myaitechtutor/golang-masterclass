package main

import("fmt";"runtime";"sync")
func runWithLimit(n int)int{old:=runtime.GOMAXPROCS(n);defer runtime.GOMAXPROCS(old);var wg sync.WaitGroup;wg.Add(2);for i:=0;i<2;i++{go func(){defer wg.Done();runtime.Gosched()}()};wg.Wait();return runtime.GOMAXPROCS(0)}
func main(){fmt.Println("limit:",runWithLimit(2))}
