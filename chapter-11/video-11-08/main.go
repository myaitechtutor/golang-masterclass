package main

import("context";"fmt")
func stream(ctx context.Context)(<-chan int,<-chan struct{}){out:=make(chan int);done:=make(chan struct{});go func(){defer close(done);defer close(out);for i:=0;;i++{select{case <-ctx.Done():return;case out<-i:}}}();return out,done}
func main(){ctx,cancel:=context.WithCancel(context.Background());out,done:=stream(ctx);fmt.Println(<-out);cancel();<-done}
