package main

import("fmt";"time";"context")
func ticks(ctx context.Context,interval time.Duration,n int)int{if n<=0||interval<=0{return 0};ticker:=time.NewTicker(interval);defer ticker.Stop();count:=0;for count<n{select{case <-ctx.Done():return count;case <-ticker.C:count++}};return count}
func main(){ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel();fmt.Println(time.Now().Format(time.RFC3339));timer:=time.NewTimer(time.Millisecond);defer timer.Stop();<-timer.C;fmt.Println(ticks(ctx,10*time.Millisecond,3))}
