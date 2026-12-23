package main

import("fmt";"time";"errors")
var ErrTimeout=errors.New("timeout")
func await(ch <-chan int,d time.Duration)(int,error){timer:=time.NewTimer(d);defer timer.Stop();select{case v,ok:=<-ch:if !ok{return 0,errors.New("channel closed")};return v,nil;case <-timer.C:return 0,ErrTimeout}}
func main(){ch:=make(chan int,1);ch<-42;fmt.Println(await(ch,time.Second));fmt.Println(await(nil,time.Millisecond))}
