package main

import("fmt";"sync";"sync/atomic")
func bounded(n,limit int)int64{if limit<1{limit=1};sem:=make(chan struct{},limit);var wg sync.WaitGroup;var done atomic.Int64;for i:=0;i<n;i++{sem<-struct{}{};wg.Add(1);go func(){defer wg.Done();defer func(){<-sem}();done.Add(1)}()};wg.Wait();return done.Load()}
func main(){fmt.Println(bounded(20,3))}
