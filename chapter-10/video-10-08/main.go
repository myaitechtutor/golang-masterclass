package main

import("fmt";"sync")
type Counter struct{mu sync.RWMutex;n int}
func(c *Counter)Inc(){c.mu.Lock();defer c.mu.Unlock();c.n++}
func(c *Counter)Value()int{c.mu.RLock();defer c.mu.RUnlock();return c.n}
func count(n int)int{var c Counter;var wg sync.WaitGroup;for i:=0;i<n;i++{wg.Add(1);go func(){defer wg.Done();c.Inc()}()};wg.Wait();return c.Value()}
func main(){fmt.Println(count(100))}
