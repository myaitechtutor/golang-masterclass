package main

import("fmt";"sync";"sync/atomic")
func count(n int)int64{var c atomic.Int64;var wg sync.WaitGroup;for i:=0;i<n;i++{wg.Add(1);go func(){defer wg.Done();c.Add(1)}()};wg.Wait();return c.Load()}
func main(){fmt.Println(count(1000))}
