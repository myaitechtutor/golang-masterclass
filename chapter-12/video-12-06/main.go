package main

import("fmt";"runtime")
func allocate(n int)[][]byte{blocks:=make([][]byte,n);for i:=range blocks{blocks[i]=make([]byte,1024);blocks[i][0]=1};return blocks}
func main(){var before,after runtime.MemStats;runtime.ReadMemStats(&before);blocks:=allocate(1000);runtime.ReadMemStats(&after);runtime.KeepAlive(blocks);fmt.Println("allocated bytes delta:",after.TotalAlloc-before.TotalAlloc);blocks=nil;runtime.GC();runtime.ReadMemStats(&after);fmt.Println("heap bytes:",after.HeapAlloc)}
